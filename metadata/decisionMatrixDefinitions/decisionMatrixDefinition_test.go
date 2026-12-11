package decisionMatrixDefinitions

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleMatrix = `<?xml version="1.0" encoding="UTF-8"?>
<DecisionMatrixDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Shipping Rate</label>
    <processType>Bre</processType>
    <type>Standard</type>
    <versions>
        <fullName>Shipping_Rate_V2</fullName>
        <columns>
            <columnType>Input</columnType>
            <dataType>Text</dataType>
            <displaySequence>1</displaySequence>
            <isWildcardColumn>false</isWildcardColumn>
            <name>Region</name>
        </columns>
        <columns>
            <columnType>Output</columnType>
            <dataType>Percent</dataType>
            <displaySequence>2</displaySequence>
            <isWildcardColumn>false</isWildcardColumn>
            <name>Rate</name>
        </columns>
        <decisionMatrixDefinition>Shipping_Rate</decisionMatrixDefinition>
        <label>Shipping Rate V2</label>
        <rank>2</rank>
        <startDate>2026-10-29T00:00:00.000Z</startDate>
        <status>Active</status>
        <versionNumber>2</versionNumber>
    </versions>
</DecisionMatrixDefinition>
`

func TestOpenReadsVersionsAndColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Shipping_Rate.decisionMatrixDefinition")
	if err := os.WriteFile(path, []byte(sampleMatrix), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := string(d.Type()); got != "DecisionMatrixDefinition" {
		t.Errorf("Type = %q", got)
	}
	if d.Label.String() != "Shipping Rate" || d.ProcessType.String() != "Bre" || d.MatrixType.String() != "Standard" {
		t.Errorf("definition = %q %q %q", d.Label.String(), d.ProcessType.String(), d.MatrixType.String())
	}
	if len(d.Versions) != 1 {
		t.Fatalf("versions = %d", len(d.Versions))
	}
	v := d.Versions[0]
	if v.FullName.String() != "Shipping_Rate_V2" || v.Rank.String() != "2" || v.StartDate.String() != "2026-10-29T00:00:00.000Z" ||
		v.Status.String() != "Active" || v.VersionNumber.String() != "2" || v.DecisionMatrixDefinition.String() != "Shipping_Rate" {
		t.Errorf("version = %+v", v)
	}
	if len(v.Columns) != 2 || v.Columns[0].Name.String() != "Region" || v.Columns[0].ColumnType.String() != "Input" ||
		v.Columns[1].DataType.String() != "Percent" || v.Columns[1].DisplaySequence.String() != "2" || !v.Columns[1].IsWildcardColumn.IsFalse() {
		t.Errorf("columns = %+v", v.Columns)
	}
}

func TestOpenVersionReadsAVersionFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Shipping_Rate_V3.decisionMatrixVersion")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<DecisionMatrixDefinitionVersion xmlns="http://soap.sforce.com/2006/04/metadata">
    <columns>
        <columnType>Input</columnType>
        <dataType>Text</dataType>
        <displaySequence>1</displaySequence>
        <isWildcardColumn>false</isWildcardColumn>
        <name>Region</name>
    </columns>
    <decisionMatrixDefinition>Shipping_Rate</decisionMatrixDefinition>
    <label>Shipping Rate V3</label>
    <rank>3</rank>
    <status>Draft</status>
    <versionNumber>3</versionNumber>
</DecisionMatrixDefinitionVersion>
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	v, err := OpenVersion(path)
	if err != nil {
		t.Fatalf("OpenVersion: %v", err)
	}
	if got := string(v.Type()); got != "DecisionMatrixDefinitionVersion" {
		t.Errorf("Type = %q", got)
	}
	if v.DecisionMatrixDefinition.String() != "Shipping_Rate" || v.VersionNumber.String() != "3" || len(v.Columns) != 1 {
		t.Errorf("version = %+v", v.MatrixVersion)
	}
}
