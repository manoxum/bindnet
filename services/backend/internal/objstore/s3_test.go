package objstore

import (
	"net/http"
	"testing"
	"time"
)

// Vetor oficial da AWS ("Signature Version 4 - Examples of Signature
// Calculations", GET Object com Range): assinatura conhecida.
func TestSignMatchesAWSExample(t *testing.T) {
	c := NewClient("https://examplebucket.s3.amazonaws.com", "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY")
	req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	c.sign(req, time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC), "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
		"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, " +
		"Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got := req.Header.Get("Authorization"); got != want {
		t.Fatalf("Authorization\n got: %s\nwant: %s", got, want)
	}
}

func TestEscapePath(t *testing.T) {
	if got := escapePath("2026/12/a b+c.txt"); got != "2026/12/a%20b%2Bc.txt" {
		t.Fatalf("escapePath = %s", got)
	}
}
