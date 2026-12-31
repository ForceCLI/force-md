package fundraisingConfigs

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "FundraisingConfig"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// FundraisingConfig holds the fundraising settings of a Nonprofit Cloud org,
// stored as fundraisingConfigs/<Name>.fundraisingConfig.
type FundraisingConfig struct {
	metadata.MetadataInfo
	XMLName                   xml.Name     `xml:"FundraisingConfig"`
	Xmlns                     string       `xml:"xmlns,attr"`
	DonorExternalIdField      *TextLiteral `xml:"donorExternalIdField"`
	DonorMatchingMethod       *TextLiteral `xml:"donorMatchingMethod"`
	FailedTransactionCount    *IntegerText `xml:"failedTransactionCount"`
	HouseholdSoftCreditRole   *TextLiteral `xml:"householdSoftCreditRole"`
	HshdSoftCreditExclFormula *TextLiteral `xml:"hshdSoftCreditExclFormula"`
	InstallmentExtDayCount    *IntegerText `xml:"installmentExtDayCount"`
	IsHshldSoftCrAutoCrea     *BooleanText `xml:"isHshldSoftCrAutoCrea"`
	IsNextGenCmtPrcsParallel  *BooleanText `xml:"isNextGenCmtPrcsParallel"`
	LapsedUnpaidTrxnCount     *IntegerText `xml:"lapsedUnpaidTrxnCount"`
	MasterLabel               *TextLiteral `xml:"masterLabel"`
	NextGenCmtPrcsBatchSize   *IntegerText `xml:"nextGenCmtPrcsBatchSize"`
	NextGenCmtPrcsMaxThreads  *IntegerText `xml:"nextGenCmtPrcsMaxThreads"`
	OutreachSourceCodeGenFmla *TextLiteral `xml:"outreachSourceCodeGenFmla"`
	ShouldClosePaidRcrCmt     *BooleanText `xml:"shouldClosePaidRcrCmt"`
	ShouldCreateRcrSchdTrxn   *BooleanText `xml:"shouldCreateRcrSchdTrxn"`
	UtmCampaignSrcObj         *TextLiteral `xml:"utmCampaignSrcObj"`
	UtmCampaignSrcObjField    *TextLiteral `xml:"utmCampaignSrcObjField"`
	UtmMediumSrcObj           *TextLiteral `xml:"utmMediumSrcObj"`
	UtmMediumSrcObjField      *TextLiteral `xml:"utmMediumSrcObjField"`
	UtmSourceSrcObj           *TextLiteral `xml:"utmSourceSrcObj"`
	UtmSourceSrcObjField      *TextLiteral `xml:"utmSourceSrcObjField"`
}

func (s *FundraisingConfig) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *FundraisingConfig) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*FundraisingConfig, error) {
	s := &FundraisingConfig{}
	return s, metadata.ParseMetadataXml(s, path)
}
