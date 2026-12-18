package corsWhitelistOrigins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenReadsUrlPattern(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Consumer.corsWhitelistOrigin-meta.xml")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<CorsWhitelistOrigin xmlns="http://soap.sforce.com/2006/04/metadata">
    <urlPattern>https://*.example.com</urlPattern>
</CorsWhitelistOrigin>
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	origin, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if origin.UrlPattern.String() != "https://*.example.com" {
		t.Errorf("UrlPattern = %q", origin.UrlPattern.String())
	}
	if origin.Type() != NAME {
		t.Errorf("Type = %q", origin.Type())
	}
}
