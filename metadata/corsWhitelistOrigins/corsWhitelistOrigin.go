package corsWhitelistOrigins

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CorsWhitelistOrigin"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// CorsWhitelistOrigin is an origin on the org's CORS allowlist: browser code
// served from an origin matching UrlPattern may call the org's APIs. Its file
// name is the entry's developer name.
type CorsWhitelistOrigin struct {
	metadata.MetadataInfo
	XMLName    xml.Name    `xml:"CorsWhitelistOrigin"`
	Xmlns      string      `xml:"xmlns,attr"`
	UrlPattern TextLiteral `xml:"urlPattern"`
}

func (c *CorsWhitelistOrigin) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *CorsWhitelistOrigin) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CorsWhitelistOrigin, error) {
	p := &CorsWhitelistOrigin{}
	return p, metadata.ParseMetadataXml(p, path)
}
