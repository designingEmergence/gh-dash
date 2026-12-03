package tasks

import "github.com/dlvhdr/gh-dash/v4/internal/clipboard"

// withAttachments adds an --attach flag for each pasted image the comment body
// references, so gh uploads it and points the reference at the upload.
func withAttachments(args []string, body string) []string {
	for _, path := range clipboard.Attachments(body) {
		args = append(args, "--attach", path)
	}
	return args
}
