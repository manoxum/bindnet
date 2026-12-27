package authority

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"net/http"
	"strings"
)

// mobileconfigTemplate e um perfil de configuracao Apple (iOS/iPadOS/macOS)
// com um unico payload com.apple.security.root: abrir o URL no Safari
// oferece a instalacao direta da CA, sem passar por "Arquivos". O perfil
// nao e assinado (o iOS mostra "Nao verificado"), o que e esperado para
// uma CA local; a confianca total continua a ser ativada a mao.
const mobileconfigTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>PayloadContent</key>
  <array>
    <dict>
      <key>PayloadCertificateFileName</key><string>bindnet-local-ca.cer</string>
      <key>PayloadContent</key><data>%s</data>
      <key>PayloadDisplayName</key><string>%s</string>
      <key>PayloadIdentifier</key><string>local.bindnet.ca.%s.cert</string>
      <key>PayloadType</key><string>com.apple.security.root</string>
      <key>PayloadUUID</key><string>%s</string>
      <key>PayloadVersion</key><integer>1</integer>
    </dict>
  </array>
  <key>PayloadDisplayName</key><string>CA local Bindnet</string>
  <key>PayloadIdentifier</key><string>local.bindnet.ca.%s</string>
  <key>PayloadRemovalDisallowed</key><false/>
  <key>PayloadType</key><string>Configuration</string>
  <key>PayloadUUID</key><string>%s</string>
  <key>PayloadVersion</key><integer>1</integer>
</dict>
</plist>
`

// buildMobileconfig gera o perfil a partir do PEM da CA. Os UUIDs derivam
// da impressao digital, para reinstalar substituir o perfil anterior em vez
// de duplicar.
func buildMobileconfig(certificatePEM, commonName string) ([]byte, error) {
	block, _ := pem.Decode([]byte(certificatePEM))
	if block == nil {
		return nil, fmt.Errorf("certificado da CA invalido")
	}
	sum := sha256.Sum256(block.Bytes)
	short := hex.EncodeToString(sum[:8])
	payloadUUID := uuidFromHash(sum[:], 0)
	profileUUID := uuidFromHash(sum[:], 1)
	name := xmlEscape(commonName)
	body := fmt.Sprintf(mobileconfigTemplate,
		base64.StdEncoding.EncodeToString(block.Bytes), name, short, payloadUUID, short, profileUUID)
	return []byte(body), nil
}

func uuidFromHash(sum []byte, variant byte) string {
	b := make([]byte, 16)
	copy(b, sum[16:32])
	b[0] ^= variant
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := strings.ToUpper(hex.EncodeToString(b))
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func xmlEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return replacer.Replace(value)
}

// serveMobileconfig e publico como GET /api/mesh/ca: so carrega o
// certificado publico da CA, nunca a chave.
func serveMobileconfig(w http.ResponseWriter, certificatePEM, commonName string) {
	body, err := buildMobileconfig(certificatePEM, commonName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="bindnet-ca.mobileconfig"`)
	_, _ = w.Write(body)
}
