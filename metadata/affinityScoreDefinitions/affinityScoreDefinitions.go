package affinityScoreDefinitions

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "AffinityScoreDefinition"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// AffinityScoreDefinition defines how a Nonprofit Cloud org scores the
// affinity of donors from the fields of a source object, stored as
// affinityScoreDefinitions/<Name>.affinityScoreDefinition.
type AffinityScoreDefinition struct {
	metadata.MetadataInfo
	XMLName                     xml.Name     `xml:"AffinityScoreDefinition"`
	Xmlns                       string       `xml:"xmlns,attr"`
	AffinityScoreDefinitionDesc *TextLiteral `xml:"affinityScoreDefinitionDesc"`
	AffinityScoreDefinitionName *TextLiteral `xml:"affinityScoreDefinitionName"`
	AffinityScoreType           *TextLiteral `xml:"affinityScoreType"`
	MasterLabel                 *TextLiteral `xml:"masterLabel"`
	NumberOfMonths              *IntegerText `xml:"numberOfMonths"`
	NumberOfRanges              *IntegerText `xml:"numberOfRanges"`
	ScoreRangeList              *TextLiteral `xml:"scoreRangeList"`
	SourceFieldApiNameList      *TextLiteral `xml:"sourceFieldApiNameList"`
	SourceObjectApiNameList     *TextLiteral `xml:"sourceObjectApiNameList"`
	TargetFieldApiNameList      *TextLiteral `xml:"targetFieldApiNameList"`
	TargetObjectApiName         *TextLiteral `xml:"targetObjectApiName"`
}

func (s *AffinityScoreDefinition) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *AffinityScoreDefinition) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*AffinityScoreDefinition, error) {
	s := &AffinityScoreDefinition{}
	return s, metadata.ParseMetadataXml(s, path)
}
