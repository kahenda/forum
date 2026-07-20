package httputil

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderTemplate(t *testing.T) {
	dir := "web/templates"

	// Skip until Person 5's real base.html exists, since RenderTemplate
	// always loads it alongside the requested page.
	if _, err := os.Stat(filepath.Join(dir, "base.html")); err != nil {
		t.Skip("base.html not present yet; skipping until frontend templates exist")
	}

	pageContent := `{{ define "content" }}<h1>{{ .Title }}</h1>{{ end }}`
	pagePath := filepath.Join(dir, "test_page.html")

	if err := os.WriteFile(pagePath, []byte(pageContent), 0o644); err != nil {
		t.Fatalf("failed to write test page template: %v", err)
	}
	defer os.Remove(pagePath)

	w := httptest.NewRecorder()
	RenderTemplate(w, "test_page.html", map[string]interface{}{"Title": "Hello"})

	if w.Code != 200 {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.Len() == 0 {
		t.Error("expected non-empty rendered body")
	}
}
