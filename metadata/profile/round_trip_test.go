package profile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// Every element of a profile is kept and written in the order in which an org
// writes them.
func TestProfileRoundTripKeepsEveryElement(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<Profile xmlns="http://soap.sforce.com/2006/04/metadata">
    <agentAccesses>
        <agentName>Helper</agentName>
        <enabled>true</enabled>
    </agentAccesses>
    <applicationVisibilities>
        <application>Inventory</application>
        <default>true</default>
        <visible>true</visible>
    </applicationVisibilities>
    <categoryGroupVisibilities>
        <dataCategories>Tools</dataCategories>
        <dataCategories>Parts</dataCategories>
        <dataCategoryGroup>Products</dataCategoryGroup>
        <visibility>CUSTOM</visibility>
    </categoryGroupVisibilities>
    <custom>true</custom>
    <flowAccesses>
        <enabled>true</enabled>
        <flow>Restock</flow>
    </flowAccesses>
    <genComputingSummaryDefAccesses>
        <configName>Summary</configName>
        <enabled>true</enabled>
    </genComputingSummaryDefAccesses>
    <loginHours>
        <mondayEnd>1020</mondayEnd>
        <mondayStart>480</mondayStart>
        <wednesdayEnd>1440</wednesdayEnd>
        <wednesdayStart>0</wednesdayStart>
    </loginHours>
    <loginIpRanges>
        <description>Office</description>
        <endAddress>10.0.0.9</endAddress>
        <startAddress>10.0.0.1</startAddress>
    </loginIpRanges>
    <profileActionOverrides>
        <actionName>View</actionName>
        <content>Shelf_Page</content>
        <formFactor>Large</formFactor>
        <pageOrSobjectType>Shelf__c</pageOrSobjectType>
        <recordType>Shelf__c.Wide</recordType>
        <type>Flexipage</type>
    </profileActionOverrides>
    <servicePresenceStatusAccesses>
        <enabled>true</enabled>
        <servicePresenceStatus>Available</servicePresenceStatus>
    </servicePresenceStatusAccesses>
    <userLicense>Salesforce</userLicense>
</Profile>
`
	p := openProfile(t, contents)
	if p.LoginHours == nil || p.LoginHours.MondayStart == nil || *p.LoginHours.MondayStart != "480" || p.LoginHours.FridayStart != nil {
		t.Fatalf("expected the login hours of two days, got %+v", p.LoginHours)
	}
	checkRoundTrip(t, p, contents)
}

// External data source accesses are kept and written between the description
// and field permissions.
func TestProfileRoundTripKeepsExternalDataSourceAccesses(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<Profile xmlns="http://soap.sforce.com/2006/04/metadata">
    <custom>true</custom>
    <description>Inventory users</description>
    <externalDataSourceAccesses>
        <enabled>true</enabled>
        <externalDataSource>Inventory</externalDataSource>
    </externalDataSourceAccesses>
    <fieldPermissions>
        <editable>true</editable>
        <field>Zip_Code__c.Region__c</field>
        <readable>true</readable>
    </fieldPermissions>
    <userLicense>Salesforce</userLicense>
</Profile>
`
	p := openProfile(t, contents)
	if len(p.ExternalDataSourceAccesses) != 1 || p.ExternalDataSourceAccesses[0].ExternalDataSource != "Inventory" {
		t.Fatalf("expected the Inventory external data source access, got %+v", p.ExternalDataSourceAccesses)
	}
	checkRoundTrip(t, p, contents)
}

func openProfile(t *testing.T, contents string) *Profile {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Inventory.profile")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	p, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return p
}

func checkRoundTrip(t *testing.T, p *Profile, contents string) {
	t.Helper()
	out, err := internal.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the profile:\n%s", out)
	}
}
