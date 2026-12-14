package milestoneTypes

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "MilestoneType"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// MilestoneType is a milestone that entitlement processes apply to records,
// such as a first response time. Its file name is the milestone's name.
type MilestoneType struct {
	metadata.MetadataInfo
	XMLName        xml.Name     `xml:"MilestoneType"`
	Xmlns          string       `xml:"xmlns,attr"`
	Description    *TextLiteral `xml:"description"`
	RecurrenceType *TextLiteral `xml:"recurrenceType"`
}

func (c *MilestoneType) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *MilestoneType) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*MilestoneType, error) {
	p := &MilestoneType{}
	return p, metadata.ParseMetadataXml(p, path)
}
