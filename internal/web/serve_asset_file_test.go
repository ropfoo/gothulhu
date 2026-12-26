package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServeAssetFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "eye.svg")
	if err := os.WriteFile(file, []byte("<svg/>"), 0o600); err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	ServeAssetFile(w, httptest.NewRequest("GET", "/assets/eye.svg", nil), file)
	if w.Code != http.StatusOK || w.Body.String() != "<svg/>" {
		t.Errorf("got %d %q", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	ServeAssetFile(w, httptest.NewRequest("GET", "/assets/nothing.svg", nil), file+"x")
	if w.Code != http.StatusNotFound {
		t.Errorf("missing file: got %d", w.Code)
	}
}
