package participantRoles

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "ParticipantRole"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// ParticipantRole is a role a participant has on a record of a parent object,
// with the access the role gives by default, stored as
// participantRoles/<Name>.participantRole.
type ParticipantRole struct {
	metadata.MetadataInfo
	XMLName            xml.Name     `xml:"ParticipantRole"`
	Xmlns              string       `xml:"xmlns,attr"`
	DefaultAccessLevel *TextLiteral `xml:"defaultAccessLevel"`
	IsActive           *BooleanText `xml:"isActive"`
	MasterLabel        *TextLiteral `xml:"masterLabel"`
	ParentObject       *TextLiteral `xml:"parentObject"`
}

func (s *ParticipantRole) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *ParticipantRole) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*ParticipantRole, error) {
	s := &ParticipantRole{}
	return s, metadata.ParseMetadataXml(s, path)
}
