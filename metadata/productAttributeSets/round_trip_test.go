package productAttributeSets

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// An item keeps whether products are grouped by its attribute.
func TestProductAttributeSetRoundTripKeepsIsGroupedBy(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<ProductAttributeSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <developerName>Apparel</developerName>
    <masterLabel>Apparel</masterLabel>
    <productAttributeSetItems>
        <field>Color__c</field>
        <isGroupedBy>true</isGroupedBy>
        <sequence>0</sequence>
    </productAttributeSetItems>
</ProductAttributeSet>
`
	path := filepath.Join(t.TempDir(), "Apparel.productAttributeSet")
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
