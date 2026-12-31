package retrievalSummaryDefinitions

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "RetrievalSummaryDefinition"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// RetrievalSummaryDefinition defines the fields a summary of a root object's
// record shows, from the record and from record aggregations, stored as
// RetrievalSummaryDefinitions/<Name>.RetrievalSummaryDefinition.
type RetrievalSummaryDefinition struct {
	metadata.MetadataInfo
	XMLName                    xml.Name                    `xml:"RetrievalSummaryDefinition"`
	Xmlns                      string                      `xml:"xmlns,attr"`
	MasterLabel                *TextLiteral                `xml:"masterLabel"`
	RetrievalSummaryDefFields  []RetrievalSummaryDefField  `xml:"retrievalSummaryDefFields"`
	RetrievalSummaryDefObjects []RetrievalSummaryDefObject `xml:"retrievalSummaryDefObjects"`
	RootObject                 *TextLiteral                `xml:"rootObject"`
}

// RetrievalSummaryDefField is a field a retrieval summary shows.
type RetrievalSummaryDefField struct {
	Field          *TextLiteral `xml:"field"`
	SequenceNumber *IntegerText `xml:"sequenceNumber"`
}

// RetrievalSummaryDefObject is a record aggregation whose fields a retrieval
// summary shows.
type RetrievalSummaryDefObject struct {
	RecordAggregationDefinition *TextLiteral               `xml:"recordAggregationDefinition"`
	RetrievalSummaryDefFields   []RetrievalSummaryDefField `xml:"retrievalSummaryDefFields"`
	SequenceNumber              *IntegerText               `xml:"sequenceNumber"`
}

func (s *RetrievalSummaryDefinition) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *RetrievalSummaryDefinition) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*RetrievalSummaryDefinition, error) {
	s := &RetrievalSummaryDefinition{}
	return s, metadata.ParseMetadataXml(s, path)
}
