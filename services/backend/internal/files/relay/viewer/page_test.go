package viewer

import (
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/backend/internal/files/relay/hub"
)

func TestViewerPageRenders(t *testing.T) {
	rec := httptest.NewRecorder()
	ServePage(rec, &hub.Share{Name: "fotos", Kind: "folder", Items: 1, SizeBytes: 10, Entries: []hub.Entry{{Path: "fotos/<img>.png", Size: 10}}})
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `id="view"`) || strings.Contains(body, "<img>.png") {
		t.Fatalf("pagina invalida (%d); o nome tem de vir escapado", rec.Code)
	}
}

func TestPreviewKind(t *testing.T) {
	for name, want := range map[string]string{"a.PNG": "image", "v.mp4": "video", "s.mp3": "audio", "d.pdf": "pdf", "n.json": "text", "x.exe": "", "semext": ""} {
		if got := PreviewKind(name); got != want {
			t.Errorf("previewKind(%q) = %q, want %q", name, got, want)
		}
	}
}

// O ecra cheio (.lb) usa display:flex e anulava o atributo hidden: a pagina do
// link ficava coberta por uma camada desfocada e nao listava nada.
func TestViewerCSSKeepsHiddenElementsHidden(t *testing.T) {
	if !strings.Contains(string(viewerCSS), "[hidden]{display:none!important}") {
		t.Fatal("o CSS da pagina do link tem de esconder os elementos com o atributo hidden")
	}
}
