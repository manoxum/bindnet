package sites

// CertificatePaths segue o layout do nginx-ui usado pela sincronizacao de
// certificados: /etc/nginx/ssl/<nome>/.
func CertificatePaths(domain string) (string, string) {
	dir := "/etc/nginx/ssl/" + domain
	return dir + "/server.crt", dir + "/server.key"
}
