package actionableListDefinitions_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/actionableListDefinitions"
	"github.com/ForceCLI/force-md/repo"
)

// A actionable list definition file is read as its own type, and reading and writing it keeps every
// element.
func TestActionableListDefinitionRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Outreach.actionableListDefinition")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<ActionableListDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <actionableListDatasetColumns>
        <dataDomain>Dimensions</dataDomain>
        <dataType>Text</dataType>
        <displayOrder>1</displayOrder>
        <isDefault>true</isDefault>
        <isGroupedByListDefObj>false</isGroupedByListDefObj>
        <isSourceObjectField>true</isSourceObjectField>
        <isTypeAheadSearchEnabled>false</isTypeAheadSearchEnabled>
        <objectName>Contact</objectName>
        <sourceColumnApiName>Name</sourceColumnApiName>
        <sourceFieldName>Name</sourceFieldName>
    </actionableListDatasetColumns>
    <actionableListMemberStatuses>
        <iconName>standard:task</iconName>
        <status>Contacted</status>
    </actionableListMemberStatuses>
    <batchCalcJobDefinition>Outreach_Job</batchCalcJobDefinition>
    <datasetName>ds</datasetName>
    <description>Members &quot;to call&quot;</description>
    <edgeMart>Outreach_Mart</edgeMart>
    <isActive>true</isActive>
    <isProtected>false</isProtected>
    <masterLabel>Outreach</masterLabel>
    <objectName>Contact</objectName>
    <sourceObjectFieldName>AccountId</sourceObjectFieldName>
    <sourceObjectName>Contact</sourceObjectName>
    <sourceType>CrmAnalytics</sourceType>
    <type>GeneralList</type>
</ActionableListDefinition>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*actionableListDefinitions.ActionableListDefinition)
	if !ok {
		t.Fatalf("read as %T, not *actionableListDefinitions.ActionableListDefinition", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
