package transfers

import (
	"net/url"
	"strings"
)

// shareLink aponta para o portal, que qualquer dispositivo da rede abre: https://admin.X passa a http://X,
// porque quem recebe o link pode não confiar na CA local.
func shareLink(server, token string) string {
	u, err := url.Parse(server)
	if err != nil {
		return ""
	}
	if portal, admin := strings.CutPrefix(u.Host, "admin."); admin {
		u.Scheme, u.Host = "http", portal
	}
	return u.String() + "/api/files/s/" + url.PathEscape(token)
}
