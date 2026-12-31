package document

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// A document's meta file is written back with the elements it has: one with
// every element unchanged, and one with only a name without an empty public
// element.
func TestDocumentRoundTrip(t *testing.T) {
	for _, contents := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="http://soap.sforce.com/2006/04/metadata">
    <description>A logo.</description>
    <internalUseOnly>false</internalUseOnly>
    <keywords>logo brand</keywords>
    <name>Logo</name>
    <public>true</public>
</Document>
`,
		`<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="http://soap.sforce.com/2006/04/metadata">
    <name>Logo</name>
</Document>
`,
	} {
		path := filepath.Join(t.TempDir(), "logo.png-meta.xml")
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
		d, err := Open(path)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		out, err := internal.Marshal(d)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		if string(out) != contents {
			t.Errorf("round trip changed the document:\n%s", out)
		}
	}
}
