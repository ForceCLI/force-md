package cmd

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// leafElements returns "path=value" for every element of an XML document that
// has no child elements, sorted, so two documents holding the same elements
// in a different order compare equal.
func leafElements(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	var stack []string
	var text strings.Builder
	hasChild := []bool{}
	var leaves []string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if len(hasChild) > 0 {
				hasChild[len(hasChild)-1] = true
			}
			stack = append(stack, el.Name.Local)
			hasChild = append(hasChild, false)
			text.Reset()
		case xml.CharData:
			text.Write(el)
		case xml.EndElement:
			if !hasChild[len(hasChild)-1] {
				leaves = append(leaves, strings.Join(stack, "/")+"="+strings.TrimSpace(text.String()))
			}
			stack = stack[:len(stack)-1]
			hasChild = hasChild[:len(hasChild)-1]
			text.Reset()
		}
	}
	sort.Strings(leaves)
	return leaves
}

func TestCopyToSourceFormatPreservesEveryElement(t *testing.T) {
	files := map[string]string{
		"dataSources/Stub_Source.dataSource-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<ExternalDataSource xmlns="http://soap.sforce.com/2006/04/metadata">
    <customConfiguration>{&quot;noIdMapping&quot;:&quot;false&quot;}</customConfiguration>
    <endpoint>https://example.com/odata</endpoint>
    <isWritable>false</isWritable>
    <label>Stub Source</label>
    <principalType>Anonymous</principalType>
    <protocol>NoAuthentication</protocol>
    <type>OData4</type>
</ExternalDataSource>
`,
		"autoResponseRules/Case.autoResponseRules-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<AutoResponseRules xmlns="http://soap.sforce.com/2006/04/metadata">
    <autoResponseRule>
        <fullName>Case Auto Response</fullName>
        <active>true</active>
        <ruleEntry>
            <criteriaItems>
                <field>Case.Subject</field>
                <operation>startsWith</operation>
                <value>Help</value>
            </criteriaItems>
            <senderEmail>support@example.com</senderEmail>
            <senderName>Support</senderName>
            <template>unfiled$public/AutoResponse</template>
        </ruleEntry>
    </autoResponseRule>
</AutoResponseRules>
`,
		"objects/Reading__x/Reading__x.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
    <externalDataSource>Stub_Source</externalDataSource>
    <externalName>Readings</externalName>
    <label>Reading</label>
    <pluralLabel>Readings</pluralLabel>
</CustomObject>
`,
		"objects/Reading__x/fields/Value__c.field-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata">
    <fullName>Value__c</fullName>
    <externalId>false</externalId>
    <externalName>ReadingValue</externalName>
    <label>Value</label>
    <length>255</length>
    <type>Text</type>
</CustomField>
`,
		"flows/Request_Approval.flow-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <actionCalls>
        <name>Request_Approval</name>
        <label>Request Approval</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <actionName>ApprovalWorkflow</actionName>
        <actionType>approvalWorkflow</actionType>
        <isWaitUntilCompleted>true</isWaitUntilCompleted>
        <nameSegment>ApprovalWorkflow</nameSegment>
        <offset>1</offset>
        <offsetUnit>Days</offsetUnit>
        <storeOutputAutomatically>true</storeOutputAutomatically>
        <timeoutPathUsage>DisableTimeoutPath</timeoutPathUsage>
    </actionCalls>
    <apiVersion>66.0</apiVersion>
    <label>Request Approval</label>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>
`,
		"layouts/Account-Account Layout.layout-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<Layout xmlns="http://soap.sforce.com/2006/04/metadata">
    <platformActionList>
        <actionListContext>Record</actionListContext>
        <platformActionListItems>
            <actionName>Edit</actionName>
            <actionType>StandardButton</actionType>
            <sortOrder>0</sortOrder>
        </platformActionListItems>
        <relatedSourceEntity>Account</relatedSourceEntity>
    </platformActionList>
</Layout>
`,
		"reports/Sales.reportFolder-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<ReportFolder xmlns="http://soap.sforce.com/2006/04/metadata">
    <accessType>Public</accessType>
    <name>Sales</name>
</ReportFolder>
`,
		"reports/Sales/Top_Rows.report-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<Report xmlns="http://soap.sforce.com/2006/04/metadata">
    <format>Tabular</format>
    <name>Top Rows</name>
    <reportType>Opportunity</reportType>
    <rowLimit>2</rowLimit>
    <scope>organization</scope>
    <showDetails>true</showDetails>
</Report>
`,
		"milestoneTypes/First_Response.milestoneType-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<MilestoneType xmlns="http://soap.sforce.com/2006/04/metadata">
    <description>Time to the first response</description>
    <recurrenceType>none</recurrenceType>
</MilestoneType>
`,
		"entitlementProcesses/case_sla.entitlementProcess-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<EntitlementProcess xmlns="http://soap.sforce.com/2006/04/metadata">
    <SObjectType>Case</SObjectType>
    <active>true</active>
    <entryStartDateField>Case.CreatedDate</entryStartDateField>
    <exitCriteriaFilterItems>
        <field>Case.IsClosed</field>
        <operation>equals</operation>
        <value>true</value>
    </exitCriteriaFilterItems>
    <milestones>
        <isDisplayedOnLinkedEntity>false</isDisplayedOnLinkedEntity>
        <milestoneCriteriaFilterItems>
            <field>Case.Priority</field>
            <operation>equals</operation>
            <value>High</value>
        </milestoneCriteriaFilterItems>
        <milestoneName>First_Response</milestoneName>
        <minutesToComplete>30</minutesToComplete>
        <useCriteriaStartTime>false</useCriteriaStartTime>
    </milestones>
</EntitlementProcess>
`,
		"entitlementProcesses/work_order_sla.entitlementProcess-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<EntitlementProcess xmlns="http://soap.sforce.com/2006/04/metadata">
    <SObjectType>WorkOrder</SObjectType>
    <active>true</active>
    <entitlementRules>
        <criteriaBooleanFilter>1</criteriaBooleanFilter>
        <criteriaFilterItems>
            <field>WorkOrder.Priority</field>
            <operation>equals</operation>
            <value>High</value>
        </criteriaFilterItems>
        <entitlementName>Premium</entitlementName>
        <order>1</order>
    </entitlementRules>
    <entryStartDateField>WorkOrder.CreatedDate</entryStartDateField>
    <exitCriteriaFormula>WorkOrder.IsClosed</exitCriteriaFormula>
    <isRecordTypeApplied>true</isRecordTypeApplied>
    <milestones>
        <agreementType>SLA</agreementType>
        <isAgentic>false</isAgentic>
        <milestoneCompletionCriteria>
            <criteriaBooleanFilter>1</criteriaBooleanFilter>
            <criteriaObjectName>Status</criteriaObjectName>
            <criteriaObjectType>WorkOrder</criteriaObjectType>
            <milestoneCriteriaFilterItems>
                <field>WorkOrder.Status</field>
                <operation>equals</operation>
                <value>Completed</value>
            </milestoneCriteriaFilterItems>
        </milestoneCompletionCriteria>
        <milestoneName>First_Response</milestoneName>
        <milestonePauseCriteria>
            <milestoneCriteriaFormula>WorkOrder.IsStopped</milestoneCriteriaFormula>
        </milestonePauseCriteria>
        <minutesToComplete>30</minutesToComplete>
    </milestones>
    <recordType>Repair</recordType>
</EntitlementProcess>
`,
		"featureParameters/Enabled.featureParameterBoolean-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<FeatureParameterBoolean xmlns="http://soap.sforce.com/2006/04/metadata">
    <dataflowDirection>SubscriberToLmo</dataflowDirection>
    <masterLabel>Enabled</masterLabel>
    <value>true</value>
</FeatureParameterBoolean>
`,
		"featureParameters/Start.featureParameterDate-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<FeatureParameterDate xmlns="http://soap.sforce.com/2006/04/metadata">
    <dataflowDirection>LmoToSubscriber</dataflowDirection>
    <masterLabel>Start</masterLabel>
    <value>2025-06-15</value>
</FeatureParameterDate>
`,
		// Salesforce types a feature parameter by its file suffix and accepts
		// these root elements
		"featureParameters/Packaged.featureParameterBoolean-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<PackageBooleanValue xmlns="http://soap.sforce.com/2006/04/metadata">
    <dataflowDirection>LmoToSubscriber</dataflowDirection>
    <masterLabel>Packaged</masterLabel>
    <value>true</value>
</PackageBooleanValue>
`,
		"featureParameters/BooleanRoot.featureParameterInteger-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<FeatureParameterBoolean xmlns="http://soap.sforce.com/2006/04/metadata">
    <dataflowDirection>LmoToSubscriber</dataflowDirection>
    <masterLabel>Boolean Root</masterLabel>
    <value>23</value>
</FeatureParameterBoolean>
`,
		// Optional flow elements the source leaves out stay out.
		"flows/Optional_Elements.flow-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>62.0</apiVersion>
    <collectionProcessors>
        <name>Sort_Accounts</name>
        <label>Sort Accounts</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <collectionProcessorType>SortCollectionProcessor</collectionProcessorType>
        <collectionReference>Get_Accounts</collectionReference>
    </collectionProcessors>
    <label>Optional Elements</label>
    <processType>Flow</processType>
    <recordCreates>
        <name>Create_Account</name>
        <label>Create Account</label>
        <inputReference>NewAccount</inputReference>
    </recordCreates>
    <recordLookups>
        <name>Get_Accounts</name>
        <label>Get Accounts</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <getFirstRecordOnly>false</getFirstRecordOnly>
        <object>Account</object>
        <storeOutputAutomatically>true</storeOutputAutomatically>
    </recordLookups>
    <screens>
        <name>Show_Accounts</name>
        <label>Show Accounts</label>
        <allowBack>true</allowBack>
        <allowFinish>true</allowFinish>
        <allowPause>false</allowPause>
    </screens>
    <start>
        <connector>
            <targetReference>Get_Accounts</targetReference>
        </connector>
    </start>
    <status>Active</status>
    <waits>
        <name>Wait_For_Event</name>
        <label>Wait For Event</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <defaultConnectorLabel>Default</defaultConnectorLabel>
        <waitEvents>
            <name>Event_Arrives</name>
            <conditionLogic>and</conditionLogic>
            <eventType>Order_Event__e</eventType>
            <label>Event Arrives</label>
        </waitEvents>
    </waits>
</Flow>
`,
		"featureParameters/Seats.featureParameterInteger-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<FeatureParameterInteger xmlns="http://soap.sforce.com/2006/04/metadata">
    <dataflowDirection>LmoToSubscriber</dataflowDirection>
    <masterLabel>Seats</masterLabel>
    <value>10</value>
</FeatureParameterInteger>
`,
	}

	sourceDir := t.TempDir()
	targetDir := t.TempDir()
	for relativePath, content := range files {
		path := filepath.Join(sourceDir, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := CopyMetadata(sourceDir, targetDir, "source", ""); err != nil {
		t.Fatalf("CopyMetadata: %v", err)
	}

	for relativePath := range files {
		t.Run(relativePath, func(t *testing.T) {
			target := filepath.Join(targetDir, filepath.FromSlash(relativePath))
			if _, err := os.Stat(target); err != nil {
				t.Fatalf("not written: %v", err)
			}
			want := leafElements(t, filepath.Join(sourceDir, filepath.FromSlash(relativePath)))
			got := leafElements(t, target)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("elements differ\nwant:\n  %s\ngot:\n  %s", strings.Join(want, "\n  "), strings.Join(got, "\n  "))
			}
		})
	}
}
