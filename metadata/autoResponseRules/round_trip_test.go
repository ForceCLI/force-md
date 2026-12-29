package autoResponseRules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// A rule entry keeps every element of the Metadata API's RuleEntry type.
func TestAutoResponseRulesRoundTripKeepsEveryRuleEntryElement(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<AutoResponseRules xmlns="http://soap.sforce.com/2006/04/metadata">
    <autoResponseRule>
        <fullName>Standard</fullName>
        <active>true</active>
        <ruleEntry>
            <assignedTo>Support_Queue</assignedTo>
            <assignedToType>Queue</assignedToType>
            <booleanFilter>1 OR 2</booleanFilter>
            <businessHours>Default</businessHours>
            <businessHoursSource>Static</businessHoursSource>
            <criteriaItems>
                <field>Case.Origin</field>
                <operation>equals</operation>
                <value>Web</value>
            </criteriaItems>
            <criteriaItems>
                <field>Case.Subject</field>
                <operation>equals</operation>
                <valueField>Case.Description</valueField>
            </criteriaItems>
            <disableEscalationWhenModified>true</disableEscalationWhenModified>
            <escalationAction>
                <assignedTo>Tier_Two</assignedTo>
                <assignedToTemplate>Templates/Escalated</assignedToTemplate>
                <assignedToType>Queue</assignedToType>
                <minutesToEscalation>60</minutesToEscalation>
                <notifyCaseOwner>true</notifyCaseOwner>
                <notifyEmail>one@example.com</notifyEmail>
                <notifyEmail>two@example.com</notifyEmail>
                <notifyTo>manager@example.com</notifyTo>
                <notifyToTemplate>Templates/Notice</notifyToTemplate>
            </escalationAction>
            <escalationStartTime>CaseCreation</escalationStartTime>
            <notifyCcRecipients>false</notifyCcRecipients>
            <overrideExistingTeams>true</overrideExistingTeams>
            <replyToEmail>reply@example.com</replyToEmail>
            <senderEmail>sender@example.com</senderEmail>
            <senderName>Support</senderName>
            <team>Case_Team</team>
            <team>Other_Team</team>
            <template>Templates/Assigned</template>
        </ruleEntry>
    </autoResponseRule>
</AutoResponseRules>
`
	path := filepath.Join(t.TempDir(), "Case.autoResponseRules")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	p, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the file:\n%s", out)
	}
}
