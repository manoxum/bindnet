// Package objstore fala S3 (MinIO do stack ou outro compativel) com
// assinatura SigV4 feita so com a biblioteca padrao.
package objstore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Client fala com o MinIO do stack pela API S3, assinando com AWS
// Signature V4 so com a biblioteca padrao (sem SDK - mesma politica de
// dependencias do resto do backend). Corpo nao assinado
// (UNSIGNED-PAYLOAD) para enviar ficheiros em fluxo, sem os ler duas vezes.
type Client struct {
	endpoint  string // http://minio:9000
	accessKey string
	secretKey string
	region    string
	http      *http.Client
}

func NewClient(endpoint, accessKey, secretKey string) *Client {
	return &Client{endpoint: strings.TrimRight(endpoint, "/"), accessKey: accessKey, secretKey: secretKey,
		region: "us-east-1", http: &http.Client{Timeout: 0}}
}

// Do faz um pedido S3 a bucket/key (key vazia = o proprio bucket). Um
// 409 ao criar o bucket (ja existe) nao e erro. O chamador fecha o corpo.
func (c *Client) Do(ctx context.Context, method, bucket, key string, body io.Reader, size int64, contentType string) (*http.Response, error) {
	path := "/" + bucket
	if key != "" {
		path += "/" + escapePath(key)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	c.sign(req, time.Now().UTC(), unsignedPayload)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("minio inacessivel: %w", err)
	}
	if resp.StatusCode >= 300 && !(method == http.MethodPut && key == "" && resp.StatusCode == http.StatusConflict) {
		defer resp.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("minio respondeu %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

const unsignedPayload = "UNSIGNED-PAYLOAD"

func (c *Client) sign(req *http.Request, now time.Time, payloadHash string) {
	amzDate := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	headers := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	for _, optional := range []string{"content-type", "range"} {
		if req.Header.Get(optional) != "" {
			headers = append(headers, optional)
		}
	}
	sort.Strings(headers)
	var canonicalHeaders strings.Builder
	for _, h := range headers {
		value := req.Header.Get(h)
		if h == "host" {
			value = req.URL.Host
		}
		canonicalHeaders.WriteString(h + ":" + strings.TrimSpace(value) + "\n")
	}
	signed := strings.Join(headers, ";")
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), canonicalQuery(req.URL.Query()),
		canonicalHeaders.String(), signed, payloadHash}, "\n")
	scope := day + "/" + c.region + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256Hex(canonical)
	key := hmacSHA256([]byte("AWS4"+c.secretKey), day)
	key = hmacSHA256(key, c.region)
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(key, toSign))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+c.accessKey+"/"+scope+", SignedHeaders="+signed+", Signature="+signature)
}

func canonicalQuery(values url.Values) string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{}
	for _, k := range keys {
		for _, v := range values[k] {
			parts = append(parts, url.QueryEscape(k)+"="+strings.ReplaceAll(url.QueryEscape(v), "+", "%20"))
		}
	}
	return strings.Join(parts, "&")
}

func escapePath(key string) string {
	segments := strings.Split(key, "/")
	for i, s := range segments {
		segments[i] = strings.ReplaceAll(url.PathEscape(s), "+", "%2B")
	}
	return strings.Join(segments, "/")
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}
