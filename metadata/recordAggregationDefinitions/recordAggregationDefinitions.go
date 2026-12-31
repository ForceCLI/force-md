package recordAggregationDefinitions

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "RecordAggregationDefinition"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// RecordAggregationDefinition defines a rollup of records of one object onto
// records of another through the objects, join conditions and filters it
// nests, stored as
// RecordAggregationDefinitions/<Name>.RecordAggregationDefinition.
type RecordAggregationDefinition struct {
	metadata.MetadataInfo
	XMLName                   xml.Name                  `xml:"RecordAggregationDefinition"`
	Xmlns                     string                    `xml:"xmlns,attr"`
	AggregateFromObject       *TextLiteral              `xml:"aggregateFromObject"`
	AggregateToObject         *TextLiteral              `xml:"aggregateToObject"`
	AggregationType           *TextLiteral              `xml:"aggregationType"`
	BatchProcessingDefinition *TextLiteral              `xml:"batchProcessingDefinition"`
	Description               *TextLiteral              `xml:"description"`
	DisplayName               *TextLiteral              `xml:"displayName"`
	OnDemandProcDefinition    *TextLiteral              `xml:"onDemandProcDefinition"`
	RecordAggregationObjects  []RecordAggregationObject `xml:"recordAggregationObject"`
	Status                    *TextLiteral              `xml:"status"`
}

// RecordAggregationObject is an object a record aggregation passes through.
type RecordAggregationObject struct {
	AssociatedObject                *TextLiteral                     `xml:"associatedObject"`
	DeveloperName                   *TextLiteral                     `xml:"developerName"`
	FilterLogic                     *TextLiteral                     `xml:"filterLogic"`
	MasterLabel                     *TextLiteral                     `xml:"masterLabel"`
	RecordAggregationJoinConditions []RecordAggregationJoinCondition `xml:"recordAggregationJoinCondition"`
	RecordAggregationObjectFilters  []RecordAggregationObjectFilter  `xml:"recordAggregationObjectFilter"`
}

// RecordAggregationJoinCondition joins an object of a record aggregation to
// another.
type RecordAggregationJoinCondition struct {
	JoinField                      *TextLiteral `xml:"joinField"`
	NavigationSequenceNumber       *IntegerText `xml:"navigationSequenceNumber"`
	RelatedJoinField               *TextLiteral `xml:"relatedJoinField"`
	RelatedRecordAggregationObject *TextLiteral `xml:"relatedRecordAggregationObject"`
	JoinType                       *TextLiteral `xml:"type"`
}

// RecordAggregationObjectFilter is a condition on the records of an object of
// a record aggregation.
type RecordAggregationObjectFilter struct {
	AssociatedObjectField *TextLiteral `xml:"associatedObjectField"`
	Operator              *TextLiteral `xml:"operator"`
	SequenceNumber        *IntegerText `xml:"sequenceNumber"`
	Value                 *TextLiteral `xml:"value"`
}

func (s *RecordAggregationDefinition) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *RecordAggregationDefinition) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*RecordAggregationDefinition, error) {
	s := &RecordAggregationDefinition{}
	return s, metadata.ParseMetadataXml(s, path)
}
