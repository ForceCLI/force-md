package globalvalueset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// Every element of a value set, including the color and the description of a
// value, is written back as it was read.
func TestGlobalValueSetRoundTrip(t *testing.T) {
	content := `<?xml version="1.0" encoding="UTF-8"?>
<GlobalValueSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <customValue>
        <fullName>Red</fullName>
        <color>#FF0000</color>
        <default>false</default>
        <description>Stop &amp; wait</description>
        <label>Red</label>
    </customValue>
    <customValue>
        <fullName>Green</fullName>
        <default>true</default>
        <isActive>false</isActive>
        <label>Green</label>
    </customValue>
    <description>Signals</description>
    <masterLabel>Signals</masterLabel>
    <sorted>false</sorted>
</GlobalValueSet>
`
	path := filepath.Join(t.TempDir(), "Signals.globalValueSet")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := internal.WriteToFile(set, path); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != content {
		t.Errorf("got:\n%s\nwant:\n%s", written, content)
	}
}
