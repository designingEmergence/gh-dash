package clipboard

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAttachments(t *testing.T) {
	dir := PasteDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	pasted := filepath.Join(dir, "image-test-attachments.png")
	if err := os.WriteFile(pasted, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(pasted) })
	missing := filepath.Join(dir, "image-test-missing.png")

	body := "Spacing breaks here:\n" + Markdown(pasted) +
		"\nSame again " + Markdown(pasted) +
		"\nGone " + Markdown(missing) +
		"\nNot ours ![x](/tmp/elsewhere.png) and ![y](https://example.com/a.png)"

	got := Attachments(body)
	want := []string{pasted}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Attachments() = %v, want %v", got, want)
	}
}

func TestMarkdown(t *testing.T) {
	got := Markdown("/tmp/gh-dash-paste/image-1.png")
	if got != "![image-1](/tmp/gh-dash-paste/image-1.png)" {
		t.Fatalf("Markdown() = %q", got)
	}
}
