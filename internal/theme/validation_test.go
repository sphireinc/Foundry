package theme

import (
	"path/filepath"
	"testing"
)

func TestValidateTemplateParsingAcceptsTheDefaultTheme(t *testing.T) {
	root := filepath.Join("..", "..", "themes", "default")
	validateTemplateParsing(root, func(severity, path, message string) {
		t.Errorf("%s: %s: %s", severity, path, message)
	})
}
