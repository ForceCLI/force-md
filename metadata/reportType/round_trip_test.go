package reportType

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// A report type keeps every object it joins, however deep the joins are nested.
func TestReportTypeRoundTripKeepsEveryJoin(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<ReportType xmlns="http://soap.sforce.com/2006/04/metadata">
    <baseObject>Account</baseObject>
    <category>accounts</category>
    <deployed>true</deployed>
    <join>
        <join>
            <join>
                <join>
                    <outerJoin>false</outerJoin>
                    <relationship>Fourth__r</relationship>
                </join>
                <outerJoin>false</outerJoin>
                <relationship>Third__r</relationship>
            </join>
            <outerJoin>true</outerJoin>
            <relationship>Second__r</relationship>
        </join>
        <outerJoin>false</outerJoin>
        <relationship>Contacts</relationship>
    </join>
    <label>Chain</label>
</ReportType>
`
	path := filepath.Join(t.TempDir(), "Chain.reportType")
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
