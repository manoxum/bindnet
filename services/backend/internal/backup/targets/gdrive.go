package targets

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
)

// GDrive envia para a pasta "Bindnet" no Drive do utilizador.
type GDrive struct {
	ClientID, ClientSecret, RefreshToken string
}

func (GDrive) Name() string { return "gdrive" }

func (d GDrive) accessToken(ctx context.Context) (string, error) {
	var resp struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if _, err := postForm(ctx, gdriveTokenURL, url.Values{
		"client_id": {d.ClientID}, "client_secret": {d.ClientSecret},
		"refresh_token": {d.RefreshToken}, "grant_type": {"refresh_token"},
	}, &resp); err != nil {
		return "", err
	}
	if resp.AccessToken == "" {
		return "", fmt.Errorf("Google recusou o acesso (%s): ligue a conta de novo", resp.Error)
	}
	return resp.AccessToken, nil
}

func (d GDrive) call(ctx context.Context, method, endpoint, token string, body *bytes.Buffer, contentType string, out any) error {
	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(body.Bytes())
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("Google Drive inacessivel")
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && !(method == http.MethodDelete && resp.StatusCode == http.StatusNotFound) {
		return fmt.Errorf("Google Drive respondeu %d", resp.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (d GDrive) folderID(ctx context.Context, token string) (string, error) {
	q := url.Values{"q": {"name = '" + gdriveFolderName + "' and mimeType = 'application/vnd.google-apps.folder' and trashed = false"}, "fields": {"files(id)"}}
	var list struct {
		Files []struct {
			ID string `json:"id"`
		} `json:"files"`
	}
	if err := d.call(ctx, http.MethodGet, gdriveFilesURL+"?"+q.Encode(), token, nil, "", &list); err != nil {
		return "", err
	}
	if len(list.Files) > 0 {
		return list.Files[0].ID, nil
	}
	meta, _ := json.Marshal(map[string]string{"name": gdriveFolderName, "mimeType": "application/vnd.google-apps.folder"})
	var created struct {
		ID string `json:"id"`
	}
	err := d.call(ctx, http.MethodPost, gdriveFilesURL+"?fields=id", token, bytes.NewBuffer(meta), "application/json", &created)
	return created.ID, err
}

func (d GDrive) Upload(ctx context.Context, fileName string, data []byte) (string, error) {
	token, err := d.accessToken(ctx)
	if err != nil {
		return "", err
	}
	folder, err := d.folderID(ctx, token)
	if err != nil {
		return "", err
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	metaPart, _ := writer.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/json; charset=UTF-8"}})
	_ = json.NewEncoder(metaPart).Encode(map[string]any{"name": fileName, "parents": []string{folder}})
	filePart, _ := writer.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/octet-stream"}})
	_, _ = filePart.Write(data)
	_ = writer.Close()
	var created struct {
		ID string `json:"id"`
	}
	err = d.call(ctx, http.MethodPost, gdriveUploadURL, token, &body, "multipart/related; boundary="+writer.Boundary(), &created)
	return created.ID, err
}

func (d GDrive) Remove(ctx context.Context, ref string) error {
	token, err := d.accessToken(ctx)
	if err != nil {
		return err
	}
	return d.call(ctx, http.MethodDelete, gdriveFilesURL+"/"+url.PathEscape(ref), token, nil, "", nil)
}
