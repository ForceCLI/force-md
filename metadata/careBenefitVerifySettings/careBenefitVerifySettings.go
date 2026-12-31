package careBenefitVerifySettings

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CareBenefitVerifySettings"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// CareBenefitVerifySettings configures the service a Health Cloud or Life
// Sciences Cloud org calls to verify a patient's insurance benefits. An org
// has any number, each stored as
// careBenefitVerifySettings/<Name>.careBenefitVerifySettings.
type CareBenefitVerifySettings struct {
	metadata.MetadataInfo
	XMLName                    xml.Name     `xml:"CareBenefitVerifySettings"`
	Xmlns                      string       `xml:"xmlns,attr"`
	CodeSetType                *TextLiteral `xml:"codeSetType"`
	DefaultNpi                 *TextLiteral `xml:"defaultNpi"`
	GeneralPlanServiceTypeCode *TextLiteral `xml:"generalPlanServiceTypeCode"`
	IsDefault                  *BooleanText `xml:"isDefault"`
	MasterLabel                *TextLiteral `xml:"masterLabel"`
	OrganizationName           *TextLiteral `xml:"organizationName"`
	ServiceApexClass           *TextLiteral `xml:"serviceApexClass"`
	ServiceNamedCredential     *TextLiteral `xml:"serviceNamedCredential"`
	ServiceTypeSourceSystem    *TextLiteral `xml:"serviceTypeSourceSystem"`
	UriPath                    *TextLiteral `xml:"uriPath"`
}

func (s *CareBenefitVerifySettings) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *CareBenefitVerifySettings) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CareBenefitVerifySettings, error) {
	s := &CareBenefitVerifySettings{}
	return s, metadata.ParseMetadataXml(s, path)
}
