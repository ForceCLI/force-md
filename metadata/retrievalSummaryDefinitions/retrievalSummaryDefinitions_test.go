package retrievalSummaryDefinitions_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/retrievalSummaryDefinitions"
	"github.com/ForceCLI/force-md/repo"
)

// A retrieval summary definition file is read as its own type, and reading and writing it keeps every
// element.
func TestRetrievalSummaryDefinitionRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Probe_Summary.RetrievalSummaryDefinition")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<RetrievalSummaryDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <masterLabel>Probe Summary</masterLabel>
    <retrievalSummaryDefFields>
        <field>Account.Name</field>
        <sequenceNumber>1</sequenceNumber>
    </retrievalSummaryDefFields>
    <retrievalSummaryDefFields>
        <field>Account.Phone</field>
        <sequenceNumber>0</sequenceNumber>
    </retrievalSummaryDefFields>
    <retrievalSummaryDefObjects>
        <recordAggregationDefinition>Probe_Account_Contacts</recordAggregationDefinition>
        <retrievalSummaryDefFields>
            <field>Contact.Name</field>
            <sequenceNumber>1</sequenceNumber>
        </retrievalSummaryDefFields>
        <sequenceNumber>1</sequenceNumber>
    </retrievalSummaryDefObjects>
    <retrievalSummaryDefObjects>
        <recordAggregationDefinition>Probe_Account_Opportunities</recordAggregationDefinition>
        <sequenceNumber>0</sequenceNumber>
    </retrievalSummaryDefObjects>
    <rootObject>Account</rootObject>
</RetrievalSummaryDefinition>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*retrievalSummaryDefinitions.RetrievalSummaryDefinition)
	if !ok {
		t.Fatalf("read as %T, not *retrievalSummaryDefinitions.RetrievalSummaryDefinition", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
