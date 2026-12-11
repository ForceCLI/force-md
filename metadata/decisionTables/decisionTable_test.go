package decisionTables

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleTable = `<?xml version="1.0" encoding="UTF-8"?>
<DecisionTable xmlns="http://soap.sforce.com/2006/04/metadata">
    <collectOperator>None</collectOperator>
    <conditionCriteria>1</conditionCriteria>
    <conditionType>All</conditionType>
    <dataSourceType>CsvUpload</dataSourceType>
    <decisionTableFileImportVersions>
        <lastSyncDate>2026-11-04T12:07:26Z</lastSyncDate>
        <rank>1</rank>
        <refreshStatus>Completed</refreshStatus>
        <startDate>2026-10-07T14:56:29Z</startDate>
        <uploadStatus>Completed</uploadStatus>
        <versionName>Region Owner V1</versionName>
        <versionNumber>1</versionNumber>
        <versionStatus>Active</versionStatus>
    </decisionTableFileImportVersions>
    <decisionTableParameters>
        <dataType>String</dataType>
        <fieldName>Region</fieldName>
        <isGroupByField>false</isGroupByField>
        <isRequired>true</isRequired>
        <operator>Equals</operator>
        <sequence>1</sequence>
        <sortType>None</sortType>
        <usage>INPUT</usage>
    </decisionTableParameters>
    <decisionTableParameters>
        <dataType>String</dataType>
        <fieldName>OwnerName</fieldName>
        <isGroupByField>false</isGroupByField>
        <isRequired>false</isRequired>
        <sortType>None</sortType>
        <usage>OUTPUT</usage>
    </decisionTableParameters>
    <description>Returns the owner of a region</description>
    <doesConsiderNullValue>false</doesConsiderNullValue>
    <dtRowLevelOverrideType>None</dtRowLevelOverrideType>
    <executionType>HBASE</executionType>
    <filterResultBy>FirstMatch</filterResultBy>
    <hasIncrementalSyncFailed>false</hasIncrementalSyncFailed>
    <isBestFitEnabled>false</isBestFitEnabled>
    <isIncrementalSyncEnabled>false</isIncrementalSyncEnabled>
    <isVersioned>true</isVersioned>
    <setupName>Region Owner</setupName>
    <sourceObject>CSV</sourceObject>
    <status>Active</status>
    <type>MediumVolume</type>
    <uploadStatus>Completed</uploadStatus>
</DecisionTable>
`

func TestOpenReadsParametersAndVersions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Region_Owner.decisionTable")
	if err := os.WriteFile(path, []byte(sampleTable), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := string(d.Type()); got != "DecisionTable" {
		t.Errorf("Type = %q", got)
	}
	if d.SetupName.String() != "Region Owner" || d.SourceObject.String() != "CSV" || d.DataSourceType.String() != "CsvUpload" ||
		d.FilterResultBy.String() != "FirstMatch" || d.TableType.String() != "MediumVolume" || !d.IsVersioned.IsTrue() {
		t.Errorf("table = %+v", d)
	}
	if len(d.DecisionTableParameters) != 2 {
		t.Fatalf("parameters = %d", len(d.DecisionTableParameters))
	}
	in, out := d.DecisionTableParameters[0], d.DecisionTableParameters[1]
	if in.FieldName.String() != "Region" || in.Usage.String() != "INPUT" || !in.IsRequired.IsTrue() || in.Operator.String() != "Equals" || in.Sequence.String() != "1" {
		t.Errorf("input = %+v", in)
	}
	if out.FieldName.String() != "OwnerName" || out.Usage.String() != "OUTPUT" || out.Operator != nil {
		t.Errorf("output = %+v", out)
	}
	if len(d.DecisionTableFileImportVersions) != 1 || d.DecisionTableFileImportVersions[0].VersionStatus.String() != "Active" {
		t.Errorf("versions = %+v", d.DecisionTableFileImportVersions)
	}
}
