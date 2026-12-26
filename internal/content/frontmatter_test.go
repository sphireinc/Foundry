package content

import "testing"

func TestParseDocument(t *testing.T) {
	doc := []byte("---\ntitle: Hello\nslug: hello\n---\n\nBody")
	fm, body, err := ParseDocument(doc)
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	if fm.Title != "Hello" || fm.Slug != "hello" || body != "\nBody" {
		t.Fatalf("unexpected parse result: %#v %q", fm, body)
	}
}

func TestParseDocumentError(t *testing.T) {
	if _, _, err := ParseDocument([]byte("---\ntitle: [\n---")); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestParseDocumentUTF8BOM(t *testing.T) {
	// Editors such as Windows Notepad prepend a UTF-8 byte order mark.
	doc := []byte("\xef\xbb\xbf---\ntitle: Hello\nslug: hello\n---\n\nBody")
	fm, body, err := ParseDocument(doc)
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	if fm.Title != "Hello" || fm.Slug != "hello" || body != "\nBody" {
		t.Fatalf("unexpected parse result: %#v %q", fm, body)
	}

	// A BOM-prefixed document without front matter keeps its body, minus the BOM.
	fm, body, err = ParseDocument([]byte("\xef\xbb\xbfJust text"))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	if fm.Title != "" || body != "Just text" {
		t.Fatalf("unexpected parse result: %#v %q", fm, body)
	}
}
