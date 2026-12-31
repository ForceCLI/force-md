package sharingrules

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// Rules that share to a role and its internal subordinates, or to all
// internal users, are written back as Salesforce writes them.
func TestSharingRulesRoundTrip(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<SharingRules xmlns="http://soap.sforce.com/2006/04/metadata">
    <sharingCriteriaRules>
        <fullName>Admissions_Director</fullName>
        <accessLevel>Edit</accessLevel>
        <label>Admissions Director</label>
        <sharedTo>
            <roleAndSubordinatesInternal>Admissions_Director</roleAndSubordinatesInternal>
        </sharedTo>
        <criteriaItems>
            <field>Type</field>
            <operation>equals</operation>
            <value>Prospect</value>
        </criteriaItems>
        <includeRecordsOwnedByAll>true</includeRecordsOwnedByAll>
    </sharingCriteriaRules>
    <sharingOwnerRules>
        <fullName>All_Internal</fullName>
        <accessLevel>Read</accessLevel>
        <label>All Internal</label>
        <sharedTo>
            <allInternalUsers></allInternalUsers>
        </sharedTo>
        <sharedFrom>
            <roleAndSubordinatesInternal>Outreach_Manager</roleAndSubordinatesInternal>
        </sharedFrom>
    </sharingOwnerRules>
</SharingRules>
`
	path := filepath.Join(t.TempDir(), "Account.sharingRules")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(r)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the sharing rules:\n%s", out)
	}
}

// A guest user sharing rule keeps every criteria item and its boolean filter.
func TestGuestRuleRoundTripKeepsEveryCriteriaItem(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<SharingRules xmlns="http://soap.sforce.com/2006/04/metadata">
    <sharingGuestRules>
        <fullName>Open_Phoenix</fullName>
        <accessLevel>Read</accessLevel>
        <label>Open Phoenix</label>
        <sharedTo>
            <guestUser>Reference_Site</guestUser>
        </sharedTo>
        <booleanFilter>1 OR 2</booleanFilter>
        <criteriaItems>
            <field>Region__c</field>
            <operation>equals</operation>
            <value>Phoenix</value>
        </criteriaItems>
        <criteriaItems>
            <field>Status__c</field>
            <operation>equals</operation>
            <value>Open</value>
        </criteriaItems>
        <includeHVUOwnedRecords>false</includeHVUOwnedRecords>
    </sharingGuestRules>
</SharingRules>
`
	path := filepath.Join(t.TempDir(), "Widget__c.sharingRules")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(r.SharingGuestRules) != 1 {
		t.Fatalf("expected one guest rule, got %d", len(r.SharingGuestRules))
	}
	rule := r.SharingGuestRules[0]
	if len(rule.CriteriaItems) != 2 || rule.CriteriaItems[0].Field.Text != "Region__c" || rule.CriteriaItems[1].Field.Text != "Status__c" {
		t.Errorf("criteria items = %+v", rule.CriteriaItems)
	}
	if rule.BooleanFilter == nil || rule.BooleanFilter.Text != "1 OR 2" {
		t.Errorf("boolean filter = %+v", rule.BooleanFilter)
	}
	out, err := internal.Marshal(r)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the guest rule:\n%s", out)
	}
}

// Every element of the Metadata API's SharingRules is written back
// unchanged: territory rules, a guest rule's account settings, a criteria
// item that compares with another field, and each kind of principal a rule
// shares to or from.
func TestSharingRulesRoundTripKeepsEveryElement(t *testing.T) {
	principals := []string{
		"<allRestrictedEmployeeUsers></allRestrictedEmployeeUsers>",
		"<channelProgramGroup>Program_Group</channelProgramGroup>",
		"<channelProgramGroups>Program_Groups</channelProgramGroups>",
		"<groups>Sales_Group</groups>",
		"<managerSubordinates>manager@example.com</managerSubordinates>",
		"<managers>manager@example.com</managers>",
		"<roles>Sales_Rep</roles>",
		"<rolesAndSubordinates>Sales_Manager</rolesAndSubordinates>",
		"<territories>West</territories>",
		"<territoriesAndSubordinates>Americas</territoriesAndSubordinates>",
		"<territory>East</territory>",
		"<territoryAndSubordinates>Europe</territoryAndSubordinates>",
	}
	var rules strings.Builder
	for i, principal := range principals {
		fmt.Fprintf(&rules, `    <sharingOwnerRules>
        <fullName>Owner_%d</fullName>
        <accessLevel>Read</accessLevel>
        <label>Owner %d</label>
        <sharedTo>
            %s
        </sharedTo>
        <sharedFrom>
            %s
        </sharedFrom>
    </sharingOwnerRules>
`, i, i, principal, principal)
	}
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<SharingRules xmlns="http://soap.sforce.com/2006/04/metadata">
    <sharingCriteriaRules>
        <fullName>Same_City</fullName>
        <accessLevel>Read</accessLevel>
        <label>Same City</label>
        <sharedTo>
            <allInternalUsers></allInternalUsers>
        </sharedTo>
        <criteriaItems>
            <field>BillingCity</field>
            <operation>equals</operation>
            <valueField>ShippingCity</valueField>
        </criteriaItems>
        <includeRecordsOwnedByAll>true</includeRecordsOwnedByAll>
    </sharingCriteriaRules>
    <sharingGuestRules>
        <fullName>Guest_Accounts</fullName>
        <accessLevel>Read</accessLevel>
        <accountSettings>
            <caseAccessLevel>None</caseAccessLevel>
            <contactAccessLevel>None</contactAccessLevel>
            <opportunityAccessLevel>None</opportunityAccessLevel>
        </accountSettings>
        <label>Guest Accounts</label>
        <sharedTo>
            <guestUser>Site</guestUser>
        </sharedTo>
        <criteriaItems>
            <field>Type</field>
            <operation>equals</operation>
            <value>Customer</value>
        </criteriaItems>
        <includeHVUOwnedRecords>false</includeHVUOwnedRecords>
    </sharingGuestRules>
` + rules.String() + `    <sharingTerritoryRules>
        <fullName>West_To_East</fullName>
        <accessLevel>Edit</accessLevel>
        <accountSettings>
            <caseAccessLevel>Read</caseAccessLevel>
            <contactAccessLevel>Read</contactAccessLevel>
            <opportunityAccessLevel>None</opportunityAccessLevel>
        </accountSettings>
        <description>Shares the West accounts with East.</description>
        <label>West To East</label>
        <sharedTo>
            <territory>East</territory>
        </sharedTo>
        <sharedFrom>
            <territoryAndSubordinates>West</territoryAndSubordinates>
        </sharedFrom>
    </sharingTerritoryRules>
</SharingRules>
`
	path := filepath.Join(t.TempDir(), "Account.sharingRules")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(r)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the sharing rules:\n%s", out)
	}
}
