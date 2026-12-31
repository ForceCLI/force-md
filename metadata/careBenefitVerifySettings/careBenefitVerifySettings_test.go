package careBenefitVerifySettings_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/careBenefitVerifySettings"
	"github.com/ForceCLI/force-md/repo"
)

// A care benefit verify settings file is read as its own type, not as
// settings, and reading and writing it keeps every element.
func TestCareBenefitVerifySettingsRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Benefit.careBenefitVerifySettings")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<CareBenefitVerifySettings xmlns="http://soap.sforce.com/2006/04/metadata">
    <codeSetType>X12</codeSetType>
    <defaultNpi>1234567890</defaultNpi>
    <generalPlanServiceTypeCode>30</generalPlanServiceTypeCode>
    <isDefault>true</isDefault>
    <masterLabel>Benefit</masterLabel>
    <organizationName>Acme &amp; Sons</organizationName>
    <serviceApexClass>BenefitService</serviceApexClass>
    <serviceNamedCredential>BenefitCredential</serviceNamedCredential>
    <serviceTypeSourceSystem>Payer</serviceTypeSourceSystem>
    <uriPath>/benefits</uriPath>
</CareBenefitVerifySettings>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	settings, ok := parsed.(*careBenefitVerifySettings.CareBenefitVerifySettings)
	if !ok {
		t.Fatalf("read as %T, not *CareBenefitVerifySettings", parsed)
	}
	written, err := internal.Marshal(settings)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
