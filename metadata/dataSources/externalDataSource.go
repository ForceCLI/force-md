package datasource

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "ExternalDataSource"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type ExternalDataSource struct {
	metadata.MetadataInfo
	XMLName             xml.Name     `xml:"ExternalDataSource"`
	Xmlns               string       `xml:"xmlns,attr"`
	AuthProvider        *TextLiteral `xml:"authProvider"`
	Certificate         *TextLiteral `xml:"certificate"`
	CustomConfiguration *TextLiteral `xml:"customConfiguration"`
	CustomHttpHeaders   []struct {
		Description      *TextLiteral `xml:"description"`
		HeaderFieldName  TextLiteral  `xml:"headerFieldName"`
		HeaderFieldValue TextLiteral  `xml:"headerFieldValue"`
		IsActive         *TextLiteral `xml:"isActive"`
	} `xml:"customHttpHeaders"`
	Endpoint                   *TextLiteral `xml:"endpoint"`
	ExternalDataSrcDescriptors []struct {
		FullName           *TextLiteral `xml:"fullName"`
		CustomObject       *TextLiteral `xml:"customObject"`
		Descriptor         *TextLiteral `xml:"descriptor"`
		DescriptorVersion  *TextLiteral `xml:"descriptorVersion"`
		DeveloperName      *TextLiteral `xml:"developerName"`
		ExternalDataSource *TextLiteral `xml:"externalDataSource"`
		Subtype            *TextLiteral `xml:"subtype"`
		SystemVersion      *TextLiteral `xml:"systemVersion"`
		Type               *TextLiteral `xml:"type"`
	} `xml:"externalDataSrcDescriptors"`
	IsWritable *struct {
		Text string `xml:",chardata"`
	} `xml:"isWritable"`
	Label struct {
		Text string `xml:",chardata"`
	} `xml:"label"`
	NamedCredential   *TextLiteral `xml:"namedCredential"`
	OauthRefreshToken *TextLiteral `xml:"oauthRefreshToken"`
	OauthScope        *TextLiteral `xml:"oauthScope"`
	OauthToken        *TextLiteral `xml:"oauthToken"`
	Password          *TextLiteral `xml:"password"`
	PrincipalType     struct {
		Text string `xml:",chardata"`
	} `xml:"principalType"`
	Protocol struct {
		Text string `xml:",chardata"`
	} `xml:"protocol"`
	Repository     *TextLiteral `xml:"repository"`
	DataSourceType struct {
		Text string `xml:",chardata"`
	} `xml:"type"`
	Username *TextLiteral `xml:"username"`
	Version  *TextLiteral `xml:"version"`
}

func (c *ExternalDataSource) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *ExternalDataSource) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*ExternalDataSource, error) {
	p := &ExternalDataSource{}
	return p, metadata.ParseMetadataXml(p, path)
}
