package providers

import (
	"testing"
	"time"
)

func TestLEAPInlineBundleRejectsDirectivesAndUnknownBlocks(t *testing.T) {
	now := time.Now()
	ca, cert, key := leapFixture(t, now)
	valid := "<key>\n" + key + "</key>\n<cert>\n" + cert + "</cert>\n<ca>\n" + ca + "</ca>\n"
	for _, bad := range []string{"up /evil\n" + key + cert + ca, valid + "up /evil\n", valid + "<script>/evil</script>", "<key>" + key, valid + "<key>" + key + "</key>"} {
		if _, err := parseLEAPMaterial("", bad, now); err == nil {
			t.Fatal("unknown directive or malformed inline bundle accepted")
		}
	}
}
