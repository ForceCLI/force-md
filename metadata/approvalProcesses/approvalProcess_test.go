package approvalProcesses

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ForceCLI/force-md/internal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseActionLists(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<ApprovalProcess xmlns="http://soap.sforce.com/2006/04/metadata">
    <active>true</active>
    <approvalStep>
        <allowDelegate>true</allowDelegate>
        <approvalActions>
            <action>
                <name>Step_Approved_One</name>
                <type>FieldUpdate</type>
            </action>
            <action>
                <name>Step_Approved_Two</name>
                <type>FieldUpdate</type>
            </action>
        </approvalActions>
        <label>Step One</label>
        <name>Step_One</name>
        <rejectionActions>
            <action>
                <name>Step_Rejected_One</name>
                <type>FieldUpdate</type>
            </action>
            <action>
                <name>Step_Rejected_Two</name>
                <type>Alert</type>
            </action>
        </rejectionActions>
    </approvalStep>
    <finalApprovalActions>
        <action>
            <name>Final_Approved_One</name>
            <type>FieldUpdate</type>
        </action>
        <action>
            <name>Final_Approved_Two</name>
            <type>FieldUpdate</type>
        </action>
    </finalApprovalActions>
    <finalRejectionActions>
        <action>
            <name>Final_Rejected_One</name>
            <type>FieldUpdate</type>
        </action>
    </finalRejectionActions>
    <initialSubmissionActions>
        <action>
            <name>Submitted_One</name>
            <type>FieldUpdate</type>
        </action>
        <action>
            <name>Submitted_Two</name>
            <type>FieldUpdate</type>
        </action>
    </initialSubmissionActions>
    <label>Action Lists</label>
    <recallActions>
        <action>
            <name>Recalled_One</name>
            <type>FieldUpdate</type>
        </action>
        <action>
            <name>Recalled_Two</name>
            <type>FieldUpdate</type>
        </action>
    </recallActions>
</ApprovalProcess>`)

	var process ApprovalProcess
	require.NoError(t, xml.Unmarshal(data, &process))

	require.Len(t, process.ApprovalStep, 1)
	step := process.ApprovalStep[0]
	require.NotNil(t, step.ApprovalActions)
	require.Len(t, step.ApprovalActions.Action, 2)
	assert.Equal(t, "Step_Approved_One", step.ApprovalActions.Action[0].Name.Text)
	assert.Equal(t, "Step_Approved_Two", step.ApprovalActions.Action[1].Name.Text)
	require.NotNil(t, step.RejectionActions)
	require.Len(t, step.RejectionActions.Action, 2)
	assert.Equal(t, "Step_Rejected_One", step.RejectionActions.Action[0].Name.Text)
	assert.Equal(t, "Alert", step.RejectionActions.Action[1].Type.Text)

	require.NotNil(t, process.FinalApprovalActions)
	require.Len(t, process.FinalApprovalActions.Action, 2)
	assert.Equal(t, "Final_Approved_One", process.FinalApprovalActions.Action[0].Name.Text)
	require.NotNil(t, process.FinalRejectionActions)
	require.Len(t, process.FinalRejectionActions.Action, 1)
	assert.Equal(t, "Final_Rejected_One", process.FinalRejectionActions.Action[0].Name.Text)
	require.NotNil(t, process.InitialSubmissionActions)
	require.Len(t, process.InitialSubmissionActions.Action, 2)
	assert.Equal(t, "Submitted_One", process.InitialSubmissionActions.Action[0].Name.Text)
	require.NotNil(t, process.RecallActions)
	require.Len(t, process.RecallActions.Action, 2)
	assert.Equal(t, "Recalled_Two", process.RecallActions.Action[1].Name.Text)
}

const orderedApprovalProcess = `<?xml version="1.0" encoding="UTF-8"?>
<ApprovalProcess xmlns="http://soap.sforce.com/2006/04/metadata">
    <active>true</active>
    <allowRecall>true</allowRecall>
    <allowedSubmitters>
        <type>owner</type>
    </allowedSubmitters>
    <approvalPageFields>
        <field>Name</field>
    </approvalPageFields>
    <approvalStep>
        <allowDelegate>false</allowDelegate>
        <approvalActions>
            <action>
                <name>Step_Approved</name>
                <type>FieldUpdate</type>
            </action>
        </approvalActions>
        <assignedApprover>
            <approver>
                <name>Reviewer__c</name>
                <type>relatedUserField</type>
            </approver>
            <whenMultipleApprovers>FirstResponse</whenMultipleApprovers>
        </assignedApprover>
        <description>Routes the request to its reviewer.</description>
        <entryCriteria>
            <booleanFilter>1 OR 2</booleanFilter>
            <criteriaItems>
                <field>Request__c.Status__c</field>
                <operation>equals</operation>
                <value>New</value>
            </criteriaItems>
            <criteriaItems>
                <field>Request__c.Status__c</field>
                <operation>equals</operation>
                <value>Reopened</value>
            </criteriaItems>
        </entryCriteria>
        <ifCriteriaNotMet>ApproveRecord</ifCriteriaNotMet>
        <label>Review</label>
        <name>Review</name>
        <rejectBehavior>
            <type>RejectRequest</type>
        </rejectBehavior>
        <rejectionActions>
            <action>
                <name>Step_Rejected</name>
                <type>Alert</type>
            </action>
        </rejectionActions>
    </approvalStep>
    <description>Approves requests.</description>
    <emailTemplate>Approvals/Request_Submitted</emailTemplate>
    <enableMobileDeviceAccess>false</enableMobileDeviceAccess>
    <entryCriteria>
        <booleanFilter>1 OR 2</booleanFilter>
        <criteriaItems>
            <field>Request__c.Status__c</field>
            <operation>equals</operation>
            <value>New</value>
        </criteriaItems>
        <criteriaItems>
            <field>Request__c.Status__c</field>
            <operation>equals</operation>
            <value>Reopened</value>
        </criteriaItems>
    </entryCriteria>
    <finalApprovalActions>
        <action>
            <name>Final_Approved</name>
            <type>FieldUpdate</type>
        </action>
    </finalApprovalActions>
    <finalApprovalRecordLock>true</finalApprovalRecordLock>
    <finalRejectionActions>
        <action>
            <name>Final_Rejected</name>
            <type>FieldUpdate</type>
        </action>
    </finalRejectionActions>
    <finalRejectionRecordLock>false</finalRejectionRecordLock>
    <initialSubmissionActions>
        <action>
            <name>Submitted</name>
            <type>FieldUpdate</type>
        </action>
    </initialSubmissionActions>
    <label>Request Approval</label>
    <processOrder>1</processOrder>
    <recallActions>
        <action>
            <name>Recalled</name>
            <type>FieldUpdate</type>
        </action>
    </recallActions>
    <recordEditability>AdminOnly</recordEditability>
    <showApprovalHistory>true</showApprovalHistory>
</ApprovalProcess>
`

// Salesforce writes an approval process's elements, and those of its steps
// and entry criteria, in alphabetical order.
func TestWriteKeepsTheOrderSalesforceWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Request__c.Request_Approval.approvalProcess")
	require.NoError(t, os.WriteFile(path, []byte(orderedApprovalProcess), 0644))
	process, err := Open(path)
	require.NoError(t, err)
	written, err := internal.Marshal(process)
	require.NoError(t, err)
	assert.Equal(t, orderedApprovalProcess, string(written))
}

// A criteria item that compares a field with another field keeps its
// valueField, and the process keeps its post template.
func TestWriteKeepsValueFieldsAndThePostTemplate(t *testing.T) {
	contents := strings.Replace(orderedApprovalProcess, `                <value>Reopened</value>`, `                <valueField>Request__c.Prior_Status__c</valueField>`, 1)
	contents = strings.Replace(contents, `            <value>Reopened</value>`, `            <valueField>Request__c.Prior_Status__c</valueField>`, 1)
	contents = strings.Replace(contents, `    <processOrder>1</processOrder>`, "    <postTemplate>Approvals/Posted</postTemplate>\n    <processOrder>1</processOrder>", 1)
	require.Equal(t, 2, strings.Count(contents, "<valueField>"))
	path := filepath.Join(t.TempDir(), "Request__c.Request_Approval.approvalProcess")
	require.NoError(t, os.WriteFile(path, []byte(contents), 0644))
	process, err := Open(path)
	require.NoError(t, err)
	written, err := internal.Marshal(process)
	require.NoError(t, err)
	assert.Equal(t, contents, string(written))
}
