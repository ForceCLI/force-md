package careProviderAfflRoleConfigs

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CareProviderAfflRoleConfig"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// CareProviderAfflRoleConfig is a role a provider holds in an affiliation of
// a given type, stored as
// careProviderAfflRoleConfigs/<Name>.careProviderAfflRoleConfig.
type CareProviderAfflRoleConfig struct {
	metadata.MetadataInfo
	XMLName         xml.Name     `xml:"CareProviderAfflRoleConfig"`
	Xmlns           string       `xml:"xmlns,attr"`
	AffiliationType *TextLiteral `xml:"affiliationType"`
	IsProtected     *BooleanText `xml:"isProtected"`
	MasterLabel     *TextLiteral `xml:"masterLabel"`
	ProviderRole    *TextLiteral `xml:"providerRole"`
}

func (s *CareProviderAfflRoleConfig) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *CareProviderAfflRoleConfig) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CareProviderAfflRoleConfig, error) {
	s := &CareProviderAfflRoleConfig{}
	return s, metadata.ParseMetadataXml(s, path)
}
