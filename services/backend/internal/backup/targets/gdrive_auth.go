package targets

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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

// DeviceCode e a resposta do Google ao inicio do fluxo de dispositivos.
type DeviceCode struct {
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

// StartDeviceFlow pede o codigo que o utilizador introduz no Google.
func StartDeviceFlow(ctx context.Context, clientID string) (DeviceCode, error) {
	var code DeviceCode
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

// PollDeviceFlow devolve o refresh token quando o utilizador aprova;
// "pending" enquanto espera.
func PollDeviceFlow(ctx context.Context, clientID, clientSecret string, deviceCode string) (refresh string, state string, err error) {
	var resp struct {
		RefreshToken string `json:"refresh_token"`
		Error        string `json:"error"`
	}
	_, err = postForm(ctx, gdriveTokenURL, url.Values{
		"client_id": {clientID}, "client_secret": {clientSecret},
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
