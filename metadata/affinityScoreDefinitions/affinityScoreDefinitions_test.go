package affinityScoreDefinitions_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/affinityScoreDefinitions"
	"github.com/ForceCLI/force-md/repo"
)

// A affinity score definition file is read as its own type, and reading and writing it keeps every
// element.
func TestAffinityScoreDefinitionRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Probe.affinityScoreDefinition")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<AffinityScoreDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <affinityScoreDefinitionDesc>Gifts &amp; recency</affinityScoreDefinitionDesc>
    <affinityScoreDefinitionName>Probe</affinityScoreDefinitionName>
    <affinityScoreType>RFM</affinityScoreType>
    <masterLabel>Probe RFM</masterLabel>
    <numberOfMonths>12</numberOfMonths>
    <numberOfRanges>5</numberOfRanges>
    <scoreRangeList>1,2,3,4,5</scoreRangeList>
    <sourceFieldApiNameList>GiftTransaction.CurrentAmount</sourceFieldApiNameList>
    <sourceObjectApiNameList>GiftTransaction</sourceObjectApiNameList>
    <targetFieldApiNameList>Account.Description</targetFieldApiNameList>
    <targetObjectApiName>Account</targetObjectApiName>
</AffinityScoreDefinition>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*affinityScoreDefinitions.AffinityScoreDefinition)
	if !ok {
		t.Fatalf("read as %T, not *affinityScoreDefinitions.AffinityScoreDefinition", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
