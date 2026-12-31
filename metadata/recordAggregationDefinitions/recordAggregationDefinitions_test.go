package recordAggregationDefinitions_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/recordAggregationDefinitions"
	"github.com/ForceCLI/force-md/repo"
)

// A record aggregation definition file is read as its own type, and reading and writing it keeps every
// element.
func TestRecordAggregationDefinitionRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Gifts.RecordAggregationDefinition")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<RecordAggregationDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <aggregateFromObject>GiftTransaction</aggregateFromObject>
    <aggregateToObject>Account</aggregateToObject>
    <aggregationType>Record</aggregationType>
    <batchProcessingDefinition>Gifts_Batch</batchProcessingDefinition>
    <description>Gift transactions toward a donor&apos;s commitments.</description>
    <displayName>Donor Commitment Gifts</displayName>
    <onDemandProcDefinition>Gifts_On_Demand</onDemandProcDefinition>
    <recordAggregationObject>
        <associatedObject>Account</associatedObject>
        <developerName>Donor</developerName>
        <masterLabel>Donor</masterLabel>
        <recordAggregationJoinCondition>
            <joinField>Id</joinField>
            <navigationSequenceNumber>1</navigationSequenceNumber>
            <relatedJoinField>Donor</relatedJoinField>
            <relatedRecordAggregationObject>Commitment</relatedRecordAggregationObject>
            <type>AggregateTo</type>
        </recordAggregationJoinCondition>
    </recordAggregationObject>
    <recordAggregationObject>
        <associatedObject>GiftCommitment</associatedObject>
        <developerName>Commitment</developerName>
        <filterLogic>1</filterLogic>
        <masterLabel>Commitment</masterLabel>
        <recordAggregationObjectFilter>
            <associatedObjectField>Status</associatedObjectField>
            <operator>Equals</operator>
            <sequenceNumber>1</sequenceNumber>
            <value>Active</value>
        </recordAggregationObjectFilter>
    </recordAggregationObject>
    <status>Active</status>
</RecordAggregationDefinition>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*recordAggregationDefinitions.RecordAggregationDefinition)
	if !ok {
		t.Fatalf("read as %T, not *recordAggregationDefinitions.RecordAggregationDefinition", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
