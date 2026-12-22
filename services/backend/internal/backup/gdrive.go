package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
)

// Google Drive pelo fluxo OAuth de dispositivos ("TVs and Limited Input
// devices"): nao precisa de redirect URI (impossivel num dominio .local)
// e o scope drive.file esta na lista permitida desse fluxo. drive.file so
// ve os ficheiros criados pelo proprio Bindnet.
const (
	gdriveScope      = "https://www.googleapis.com/auth/drive.file"
	gdriveDeviceURL  = "https://oauth2.googleapis.com/device/code"
	gdriveTokenURL   = "https://oauth2.googleapis.com/token"
	gdriveFilesURL   = "https://www.googleapis.com/drive/v3/files"
	gdriveUploadURL  = "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart&fields=id"
	gdriveFolderName = "Bindnet"
)

type deviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

func postForm(ctx context.Context, endpoint string, form url.Values, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("Google inacessivel")
	}
	defer resp.Body.Close()
	return resp.StatusCode, json.NewDecoder(resp.Body).Decode(out)
}

func startDeviceFlow(ctx context.Context, clientID string) (deviceCode, error) {
	var code deviceCode
	var failure struct {
		Error string `json:"error"`
	}
	var raw json.RawMessage
	status, err := postForm(ctx, gdriveDeviceURL, url.Values{"client_id": {clientID}, "scope": {gdriveScope}}, &raw)
	if err != nil {
		return code, err
	}
	if status != http.StatusOK {
		_ = json.Unmarshal(raw, &failure)
		return code, fmt.Errorf("Google recusou o client ID (%s); confirme que o cliente OAuth e do tipo «TVs and Limited Input devices»", failure.Error)
	}
	return code, json.Unmarshal(raw, &code)
}

// pollDeviceFlow devolve o refresh token quando o utilizador aprova;
// "pending" enquanto espera.
func pollDeviceFlow(ctx context.Context, cfg Config, deviceCode string) (refresh string, state string, err error) {
	var resp struct {
		RefreshToken string `json:"refresh_token"`
		Error        string `json:"error"`
	}
	_, err = postForm(ctx, gdriveTokenURL, url.Values{
		"client_id": {cfg.GDriveClientID}, "client_secret": {cfg.GDriveClientSecret},
		"device_code": {deviceCode}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"},
	}, &resp)
	if err != nil {
		return "", "", err
	}
	switch {
	case resp.RefreshToken != "":
		return resp.RefreshToken, "connected", nil
	case resp.Error == "authorization_pending" || resp.Error == "slow_down":
		return "", "pending", nil
	case resp.Error == "access_denied":
		return "", "denied", nil
	case resp.Error == "expired_token":
		return "", "expired", nil
	default:
		return "", "", fmt.Errorf("Google respondeu: %s", resp.Error)
	}
}

// gdriveDestination envia para a pasta "Bindnet" no Drive do utilizador.
type gdriveDestination struct {
	clientID, clientSecret, refreshToken string
}

func (gdriveDestination) name() string { return "gdrive" }

func (d gdriveDestination) accessToken(ctx context.Context) (string, error) {
	var resp struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if _, err := postForm(ctx, gdriveTokenURL, url.Values{
		"client_id": {d.clientID}, "client_secret": {d.clientSecret},
		"refresh_token": {d.refreshToken}, "grant_type": {"refresh_token"},
	}, &resp); err != nil {
		return "", err
	}
	if resp.AccessToken == "" {
		return "", fmt.Errorf("Google recusou o acesso (%s): ligue a conta de novo", resp.Error)
	}
	return resp.AccessToken, nil
}

func (d gdriveDestination) call(ctx context.Context, method, endpoint, token string, body *bytes.Buffer, contentType string, out any) error {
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

func (d gdriveDestination) folderID(ctx context.Context, token string) (string, error) {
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

func (d gdriveDestination) upload(ctx context.Context, fileName string, data []byte) (string, error) {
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

func (d gdriveDestination) remove(ctx context.Context, ref string) error {
	token, err := d.accessToken(ctx)
	if err != nil {
		return err
	}
	return d.call(ctx, http.MethodDelete, gdriveFilesURL+"/"+url.PathEscape(ref), token, nil, "", nil)
}
