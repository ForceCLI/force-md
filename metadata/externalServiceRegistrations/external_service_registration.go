package externalServiceRegistrations

import (
	"encoding/xml"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "ExternalServiceRegistration"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// ExternalServiceRegistration mirrors the metadata API ExternalServiceRegistration
// type. The schema body itself (an OpenAPI 2.0 or 3.0 document, JSON or YAML) is
// kept verbatim in the Schema field for the consumer to parse.
type ExternalServiceRegistration struct {
	metadata.MetadataInfo
	XMLName             xml.Name `xml:"ExternalServiceRegistration"`
	Xmlns               string   `xml:"xmlns,attr"`
	CatalogedApiVersion *struct {
		Text string `xml:",chardata"`
	} `xml:"catalogedApiVersion"`
	Description *struct {
		Text string `xml:",chardata"`
	} `xml:"description"`
	ExternalServiceProviderType *struct {
		Text string `xml:",chardata"`
	} `xml:"externalServiceProviderType"`
	Label *struct {
		Text string `xml:",chardata"`
	} `xml:"label"`
	NamedCredential *struct {
		Text string `xml:",chardata"`
	} `xml:"namedCredential"`
	NamedCredentialReference *struct {
		Text string `xml:",chardata"`
	} `xml:"namedCredentialReference"`
	Operations []struct {
		Active *struct {
			Text string `xml:",chardata"`
		} `xml:"active"`
		Name *struct {
			Text string `xml:",chardata"`
		} `xml:"name"`
	} `xml:"operations"`
	ProviderAssetEndpoint *struct {
		Text string `xml:",chardata"`
	} `xml:"providerAssetEndpoint"`
	RegistrationProvider *struct {
		Text string `xml:",chardata"`
	} `xml:"registrationProvider"`
	RegistrationProviderAsset *struct {
		Text string `xml:",chardata"`
	} `xml:"registrationProviderAsset"`
	RegistrationProviderType *struct {
		Text string `xml:",chardata"`
	} `xml:"registrationProviderType"`
	RegistrationUrl *struct {
		Text string `xml:",chardata"`
	} `xml:"registrationUrl"`
	Schema *struct {
		Text string `xml:",chardata"`
	} `xml:"schema"`
	SchemaAbsoluteUrl *struct {
		Text string `xml:",chardata"`
	} `xml:"schemaAbsoluteUrl"`
	SchemaType *struct {
		Text string `xml:",chardata"`
	} `xml:"schemaType"`
	SchemaUploadFileExtension *struct {
		Text string `xml:",chardata"`
	} `xml:"schemaUploadFileExtension"`
	SchemaUploadFileName *struct {
		Text string `xml:",chardata"`
	} `xml:"schemaUploadFileName"`
	SchemaUrl *struct {
		Text string `xml:",chardata"`
	} `xml:"schemaUrl"`
	ServiceBinding *struct {
		Text string `xml:",chardata"`
	} `xml:"serviceBinding"`
	ServiceDescriptor *struct {
		Text string `xml:",chardata"`
	} `xml:"serviceDescriptor"`
	Status *struct {
		Text string `xml:",chardata"`
	} `xml:"status"`
	SystemVersion *struct {
		Text string `xml:",chardata"`
	} `xml:"systemVersion"`
}

func (c *ExternalServiceRegistration) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *ExternalServiceRegistration) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*ExternalServiceRegistration, error) {
	p := &ExternalServiceRegistration{}
	return p, metadata.ParseMetadataXml(p, path)
}
