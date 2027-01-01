package namedCredentials

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "NamedCredential"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// NamedCredential is a named credential, stored as
// namedCredentials/<Name>.namedCredential. Its elements are those of the
// WSDL's NamedCredential, in the order an org writes them: a legacy
// credential holds its endpoint and authentication settings itself, and a
// SecuredEndpoint credential holds them in its parameters and external
// credential.
type NamedCredential struct {
	metadata.MetadataInfo
	XMLName                     xml.Name                   `xml:"NamedCredential"`
	Xmlns                       string                     `xml:"xmlns,attr"`
	AllowMergeFieldsInBody      *BooleanText               `xml:"allowMergeFieldsInBody"`
	AllowMergeFieldsInHeader    *BooleanText               `xml:"allowMergeFieldsInHeader"`
	AuthProvider                *TextLiteral               `xml:"authProvider"`
	AuthTokenEndpointUrl        *TextLiteral               `xml:"authTokenEndpointUrl"`
	AwsAccessKey                *TextLiteral               `xml:"awsAccessKey"`
	AwsAccessSecret             *TextLiteral               `xml:"awsAccessSecret"`
	AwsRegion                   *TextLiteral               `xml:"awsRegion"`
	AwsService                  *TextLiteral               `xml:"awsService"`
	CalloutStatus               *TextLiteral               `xml:"calloutStatus"`
	Certificate                 *TextLiteral               `xml:"certificate"`
	Description                 *TextLiteral               `xml:"description"`
	Endpoint                    *TextLiteral               `xml:"endpoint"`
	GenerateAuthorizationHeader *BooleanText               `xml:"generateAuthorizationHeader"`
	JwtAudience                 *TextLiteral               `xml:"jwtAudience"`
	JwtFormulaSubject           *TextLiteral               `xml:"jwtFormulaSubject"`
	JwtIssuer                   *TextLiteral               `xml:"jwtIssuer"`
	JwtSigningCertificate       *TextLiteral               `xml:"jwtSigningCertificate"`
	JwtTextSubject              *TextLiteral               `xml:"jwtTextSubject"`
	JwtValidityPeriodSeconds    *IntegerText               `xml:"jwtValidityPeriodSeconds"`
	Label                       *TextLiteral               `xml:"label"`
	NamedCredentialParameters   []NamedCredentialParameter `xml:"namedCredentialParameters"`
	NamedCredentialType         *TextLiteral               `xml:"namedCredentialType"`
	OauthRefreshToken           *TextLiteral               `xml:"oauthRefreshToken"`
	OauthScope                  *TextLiteral               `xml:"oauthScope"`
	OauthToken                  *TextLiteral               `xml:"oauthToken"`
	OutboundNetworkConnection   *TextLiteral               `xml:"outboundNetworkConnection"`
	Password                    *TextLiteral               `xml:"password"`
	PrincipalType               *TextLiteral               `xml:"principalType"`
	Protocol                    *TextLiteral               `xml:"protocol"`
	Username                    *TextLiteral               `xml:"username"`
}

// NamedCredentialParameter is one parameter of a named credential, such as
// its URL or the external credential it authenticates with.
type NamedCredentialParameter struct {
	Certificate                    *TextLiteral `xml:"certificate"`
	Description                    *TextLiteral `xml:"description"`
	ExternalCredential             *TextLiteral `xml:"externalCredential"`
	GlobalNamedPrincipalCredential *BooleanText `xml:"globalNamedPrincipalCredential"`
	ManagedFeatureEnabledCallout   *BooleanText `xml:"managedFeatureEnabledCallout"`
	OutboundNetworkConnection      *TextLiteral `xml:"outboundNetworkConnection"`
	ParameterName                  *TextLiteral `xml:"parameterName"`
	ParameterType                  *TextLiteral `xml:"parameterType"`
	ParameterValue                 *TextLiteral `xml:"parameterValue"`
	ReadOnlyNamedCredential        *BooleanText `xml:"readOnlyNamedCredential"`
	SequenceNumber                 *IntegerText `xml:"sequenceNumber"`
	SystemUserNamedCredential      *BooleanText `xml:"systemUserNamedCredential"`
}

func (c *NamedCredential) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *NamedCredential) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*NamedCredential, error) {
	p := &NamedCredential{}
	return p, metadata.ParseMetadataXml(p, path)
}
