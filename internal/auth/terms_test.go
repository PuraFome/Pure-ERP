package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestTermsConfigFromEnv(t *testing.T) {
	t.Setenv("TERMS_VERSION", "")
	t.Setenv("TERMS_DOCUMENT_DIR", "")
	config, err := TermsConfigFromEnv()
	if err != nil || config.enabled() {
		t.Fatalf("unconfigured terms config = %#v, %v; want disabled", config, err)
	}

	t.Setenv("TERMS_VERSION", "v1")
	if _, err := TermsConfigFromEnv(); err == nil {
		t.Fatal("version without document directory was accepted")
	}
	t.Setenv("TERMS_VERSION", "")
	t.Setenv("TERMS_DOCUMENT_DIR", t.TempDir())
	if _, err := TermsConfigFromEnv(); err == nil {
		t.Fatal("document directory without version was accepted")
	}

	directory := t.TempDir()
	t.Setenv("TERMS_VERSION", "2026-12-v1")
	t.Setenv("TERMS_DOCUMENT_DIR", directory)
	config, err = TermsConfigFromEnv()
	if err != nil || !config.enabled() {
		t.Fatalf("configured terms = %#v, %v", config, err)
	}
	if !filepath.IsAbs(config.Directory) {
		t.Fatalf("terms directory %q is not absolute", config.Directory)
	}
}

func TestTermsDocumentRequiresExactLocaleAndHashesPublishedBytes(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "v1", "pt-BR.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	content := []byte("approved text, supplied by test")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	config := TermsConfig{Version: "v1", Directory: directory}
	document, err := config.document("pt-BR")
	if err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256(content)
	if document.content != string(content) || document.hash != want || hex.EncodeToString(document.hash[:]) != hex.EncodeToString(want[:]) {
		t.Fatalf("loaded terms document does not preserve and hash published bytes: %#v", document)
	}
	if _, err := config.document("en-GB"); err == nil {
		t.Fatal("missing en-GB document silently fell back to another locale")
	}
	for _, locale := range []string{"../pt-BR", "pt-br", "pt-BR/../../outside"} {
		if _, err := config.document(locale); err == nil {
			t.Errorf("invalid locale %q was accepted", locale)
		}
	}
}

func TestTermsVersionRejectsPathTraversal(t *testing.T) {
	for _, version := range []string{"../v1", "..", "", "v1/../v2", " v1"} {
		t.Setenv("TERMS_VERSION", version)
		t.Setenv("TERMS_DOCUMENT_DIR", t.TempDir())
		if _, err := TermsConfigFromEnv(); err == nil {
			t.Errorf("invalid terms version %q was accepted", version)
		}
	}
}
