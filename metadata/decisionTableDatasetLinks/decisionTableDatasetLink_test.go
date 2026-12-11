package decisionTableDatasetLinks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenReadsTheDecisionTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Region_Owner_Default.decisionTableDatasetLink")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<DecisionTableDatasetLink xmlns="http://soap.sforce.com/2006/04/metadata">
    <decisionTableName>Region_Owner</decisionTableName>
    <isDefault>true</isDefault>
    <setupName>Default Payload</setupName>
    <sourceObject>CSV</sourceObject>
</DecisionTableDatasetLink>
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := string(d.Type()); got != "DecisionTableDatasetLink" {
		t.Errorf("Type = %q", got)
	}
	if d.DecisionTableName.String() != "Region_Owner" || !d.IsDefault.IsTrue() || d.SetupName.String() != "Default Payload" || d.SourceObject.String() != "CSV" {
		t.Errorf("link = %+v", d)
	}
}
