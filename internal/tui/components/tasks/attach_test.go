package tasks

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dlvhdr/gh-dash/v4/internal/clipboard"
)

func TestWithAttachments(t *testing.T) {
	dir := clipboard.PasteDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	image := filepath.Join(dir, "image-test-with-attachments.png")
	if err := os.WriteFile(image, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(image) })

	base := []string{"pr", "comment", "7", "-b"}
	body := "Look " + clipboard.Markdown(image)
	got := withAttachments(append(append([]string{}, base...), body), body)
	want := append(append(append([]string{}, base...), body), "--attach", image)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("withAttachments() = %v, want %v", got, want)
	}

	plain := append(append([]string{}, base...), "No images")
	if got := withAttachments(plain, "No images"); !reflect.DeepEqual(got, plain) {
		t.Fatalf("withAttachments() without images = %v, want %v", got, plain)
	}
}
