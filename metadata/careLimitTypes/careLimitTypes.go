package careLimitTypes

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CareLimitType"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// CareLimitType is a type of limit on the care a Health Cloud or Life
// Sciences Cloud plan covers, stored as careLimitTypes/<Name>.careLimitType.
type CareLimitType struct {
	metadata.MetadataInfo
	XMLName     xml.Name     `xml:"CareLimitType"`
	Xmlns       string       `xml:"xmlns,attr"`
	IsProtected *BooleanText `xml:"isProtected"`
	LimitType   *TextLiteral `xml:"limitType"`
	MasterLabel *TextLiteral `xml:"masterLabel"`
	MetricType  *TextLiteral `xml:"metricType"`
}

func (s *CareLimitType) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *CareLimitType) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CareLimitType, error) {
	s := &CareLimitType{}
	return s, metadata.ParseMetadataXml(s, path)
}
