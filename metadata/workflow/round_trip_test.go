package workflow

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// Outbound messages, a rule's failed migration tool version, and a task with
// a description and no assignedTo or offsetFromField are written back
// unchanged.
func TestWorkflowRoundTrip(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<Workflow xmlns="http://soap.sforce.com/2006/04/metadata">
    <outboundMessages>
        <fullName>Notify_Service</fullName>
        <apiVersion>59.0</apiVersion>
        <endpointUrl>https://example.com/hook</endpointUrl>
        <fields>Id</fields>
        <fields>Name</fields>
        <includeSessionId>false</includeSessionId>
        <integrationUser>integration@example.com</integrationUser>
        <name>Notify Service</name>
        <protected>false</protected>
        <useDeadLetterQueue>false</useDeadLetterQueue>
    </outboundMessages>
    <rules>
        <fullName>Lead Created</fullName>
        <actions>
            <name>Notify_Service</name>
            <type>OutboundMessage</type>
        </actions>
        <active>false</active>
        <failedMigrationToolVersion>246.6.0</failedMigrationToolVersion>
        <formula>true</formula>
        <triggerType>onCreateOnly</triggerType>
    </rules>
    <tasks>
        <fullName>Call_Lead</fullName>
        <assignedToType>owner</assignedToType>
        <description>Call the lead within a day.</description>
        <dueDateOffset>1</dueDateOffset>
        <notifyAssignee>false</notifyAssignee>
        <priority>Normal</priority>
        <protected>false</protected>
        <status>Not Started</status>
        <subject>Call Lead</subject>
    </tasks>
</Workflow>
`
	path := filepath.Join(t.TempDir(), "Lead.workflow")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	w, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(w)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the workflow:\n%s", out)
	}
}

// A rule's criteria item that compares a field with another field keeps its
// valueField.
func TestWorkflowRuleCriteriaItemWithValueFieldRoundTrip(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<Workflow xmlns="http://soap.sforce.com/2006/04/metadata">
    <rules>
        <fullName>City Changed</fullName>
        <active>true</active>
        <criteriaItems>
            <field>Account.BillingCity</field>
            <operation>notEqual</operation>
            <valueField>Account.ShippingCity</valueField>
        </criteriaItems>
        <triggerType>onAllChanges</triggerType>
    </rules>
</Workflow>
`
	path := filepath.Join(t.TempDir(), "Account.workflow")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	w, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(w)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the workflow:\n%s", out)
	}
}

// Every element of the Metadata API's Workflow is written back unchanged:
// an alert's prompt template version, flow actions, flow automation,
// knowledge publishes, notifications and sends, and a task and an outbound
// message that leave out protected.
func TestWorkflowRoundTripKeepsEveryElement(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<Workflow xmlns="http://soap.sforce.com/2006/04/metadata">
    <alerts>
        <fullName>Notify_Owner</fullName>
        <description>Notify Owner</description>
        <promptTemplateVersion>Summary_Prompt</promptTemplateVersion>
        <protected>false</protected>
        <recipients>
            <type>owner</type>
        </recipients>
        <senderType>CurrentUser</senderType>
        <template>Templates/Owner_Notice</template>
    </alerts>
    <flowActions>
        <fullName>Start_Flow</fullName>
        <description>Start a flow</description>
        <flow>Follow_Up</flow>
        <flowInputs>
            <name>recordId</name>
            <value>{!Id}</value>
        </flowInputs>
        <flowInputs>
            <name>note</name>
        </flowInputs>
        <label>Start Flow</label>
        <language>en_US</language>
        <protected>false</protected>
    </flowActions>
    <flowAutomation>
        <fullName>Migrated_Flow</fullName>
        <activeOrLastInactiveVersion>1</activeOrLastInactiveVersion>
        <activeOrLatestVersion>1</activeOrLatestVersion>
        <activeVersion>1</activeVersion>
        <fireflyGuid>0e2b</fireflyGuid>
        <isFlowAccessEnabled>true</isFlowAccessEnabled>
        <latestVersion>1</latestVersion>
        <masterLabel>Migrated Flow</masterLabel>
        <migratedFrom>WorkflowRule</migratedFrom>
        <objectType>Account</objectType>
    </flowAutomation>
    <knowledgePublishes>
        <fullName>Publish_Article</fullName>
        <action>Publish</action>
        <description>Publish the article</description>
        <label>Publish Article</label>
        <language>en_US</language>
        <protected>false</protected>
    </knowledgePublishes>
    <notifications>
        <fullName>Owner_Alert</fullName>
        <isProtected>false</isProtected>
        <masterLabel>Owner Alert</masterLabel>
        <notificationType>Custom</notificationType>
        <refObjectApiName>Account</refObjectApiName>
        <refObjectRecordApiName>Account</refObjectRecordApiName>
        <refObjectRecordIdentifier>Id</refObjectRecordIdentifier>
        <referenceObject>Case</referenceObject>
        <relatedObjectApiRef>Account</relatedObjectApiRef>
        <status>Active</status>
        <triggerEventType>Insert</triggerEventType>
        <usageType>RelatedObject</usageType>
    </notifications>
    <outboundMessages>
        <fullName>Notify_Service</fullName>
        <apiVersion>62.0</apiVersion>
        <endpointUrl>https://example.com/hook</endpointUrl>
        <fields>Id</fields>
        <integrationUser>integration@example.com</integrationUser>
        <name>Notify Service</name>
    </outboundMessages>
    <send>
        <fullName>Send_Article</fullName>
        <action>Send</action>
        <description>Send the article</description>
        <label>Send Article</label>
        <language>en_US</language>
        <protected>false</protected>
    </send>
    <tasks>
        <fullName>Call_Owner</fullName>
        <assignedToType>owner</assignedToType>
        <dueDateOffset>1</dueDateOffset>
        <notifyAssignee>false</notifyAssignee>
        <priority>Normal</priority>
        <status>Not Started</status>
        <subject>Call Owner</subject>
    </tasks>
</Workflow>
`
	path := filepath.Join(t.TempDir(), "Account.workflow")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	w, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(w)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the workflow:\n%s", out)
	}
}
