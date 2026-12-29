package standardvalueset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// A standard value keeps its color and its reviewed flag.
func TestStandardValueSetRoundTripKeepsColorAndReviewed(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<StandardValueSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <sorted>false</sorted>
    <standardValue>
        <fullName>Open</fullName>
        <color>#FF0000</color>
        <default>true</default>
        <label>Open</label>
        <converted>false</converted>
        <reviewed>true</reviewed>
    </standardValue>
</StandardValueSet>
`
	path := filepath.Join(t.TempDir(), "LeadStatus.standardValueSet")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	p, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the file:\n%s", out)
	}
}
