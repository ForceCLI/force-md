package fundraisingConfigs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/fundraisingConfigs"
	"github.com/ForceCLI/force-md/repo"
)

// A fundraising config file is read as its own type, and reading and writing it keeps every
// element.
func TestFundraisingConfigRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "FundraisingConfig.fundraisingConfig")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<FundraisingConfig xmlns="http://soap.sforce.com/2006/04/metadata">
    <donorExternalIdField>Account.AccountNumber</donorExternalIdField>
    <donorMatchingMethod>No_Matching</donorMatchingMethod>
    <failedTransactionCount>1</failedTransactionCount>
    <householdSoftCreditRole>Household Member</householdSoftCreditRole>
    <hshdSoftCreditExclFormula>ISBLANK(Name)</hshdSoftCreditExclFormula>
    <installmentExtDayCount>1</installmentExtDayCount>
    <isHshldSoftCrAutoCrea>false</isHshldSoftCrAutoCrea>
    <isNextGenCmtPrcsParallel>false</isNextGenCmtPrcsParallel>
    <lapsedUnpaidTrxnCount>3</lapsedUnpaidTrxnCount>
    <masterLabel>Fundraising Config</masterLabel>
    <nextGenCmtPrcsBatchSize>0</nextGenCmtPrcsBatchSize>
    <nextGenCmtPrcsMaxThreads>0</nextGenCmtPrcsMaxThreads>
    <outreachSourceCodeGenFmla>&quot;SRC-&quot; &amp; Name</outreachSourceCodeGenFmla>
    <shouldClosePaidRcrCmt>false</shouldClosePaidRcrCmt>
    <shouldCreateRcrSchdTrxn>true</shouldCreateRcrSchdTrxn>
    <utmCampaignSrcObj>Campaign</utmCampaignSrcObj>
    <utmCampaignSrcObjField>Name</utmCampaignSrcObjField>
    <utmMediumSrcObj>Campaign</utmMediumSrcObj>
    <utmMediumSrcObjField>Type</utmMediumSrcObjField>
    <utmSourceSrcObj>Campaign</utmSourceSrcObj>
    <utmSourceSrcObjField>Description</utmSourceSrcObjField>
</FundraisingConfig>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*fundraisingConfigs.FundraisingConfig)
	if !ok {
		t.Fatalf("read as %T, not *fundraisingConfigs.FundraisingConfig", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
