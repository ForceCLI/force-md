package flowTest

import (
	"os"
	"path/filepath"
	"testing"
)

const isolatedDataTest = `<?xml version="1.0" encoding="UTF-8"?>
<FlowTest xmlns="http://soap.sforce.com/2006/04/metadata">
    <description>Selects a record of the isolated data</description>
    <doesSkipStartConditions>true</doesSkipStartConditions>
    <flowApiName>Example_Flow</flowApiName>
    <flowTestDataSources>
        <apexClass>FlowTestDataFactory</apexClass>
        <dataSourceType>ApexClass</dataSourceType>
    </flowTestDataSources>
    <flowTestFlowVersions>
        <flowVersionNumber>1</flowVersionNumber>
    </flowTestFlowVersions>
    <flowTestFlowVersions>
        <flowVersionNumber>2</flowVersionNumber>
    </flowTestFlowVersions>
    <isolatedObjectExternalKeys>
        <keyFields>
            <fieldName>Phone</fieldName>
        </keyFields>
        <keyFields>
            <fieldName>Name</fieldName>
        </keyFields>
        <objectType>Account</objectType>
    </isolatedObjectExternalKeys>
    <label>Test Two</label>
    <testPoints>
        <elementApiName>Start</elementApiName>
        <isUseMockOutput>false</isUseMockOutput>
        <parameters>
            <leftValueReference>$Record</leftValueReference>
            <type>InputTriggeringRecordInitial</type>
            <value>
                <jsonValue>{&quot;fields&quot;:{&quot;Phone&quot;:&quot;4155551212&quot;},&quot;attributes&quot;:{&quot;type&quot;:&quot;Account&quot;}}</jsonValue>
            </value>
        </parameters>
        <parameters>
            <leftValueReference>ScheduledPathApiName</leftValueReference>
            <type>ScheduledPath</type>
            <value>Every_Monday</value>
        </parameters>
    </testPoints>
    <testPoints>
        <assertions>
            <conditions>
                <leftValueReference>Create_Task</leftValueReference>
                <operator>WasVisited</operator>
                <rightValue>
                    <booleanValue>true</booleanValue>
                </rightValue>
            </conditions>
            <conditions>
                <leftValueReference>TaskCount</leftValueReference>
                <operator>EqualTo</operator>
                <rightValue>
                    <numberValue>2.0</numberValue>
                </rightValue>
            </conditions>
            <errorMessage>The task was not created.</errorMessage>
        </assertions>
        <elementApiName>Finish</elementApiName>
        <isUseMockOutput>false</isUseMockOutput>
    </testPoints>
    <testType>WithAssertion</testType>
</FlowTest>
`

func openFlowTest(t *testing.T, contents string) *FlowTest {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Example_Flow_Test_Two.flowtest-meta.xml")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	f, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return f
}

func TestOpenReadsIsolatedDataFlowTest(t *testing.T) {
	ft := openFlowTest(t, isolatedDataTest)

	if got := ft.FlowApiName.String(); got != "Example_Flow" {
		t.Errorf("flowApiName = %q", got)
	}
	if ft.DoesSkipStartConditions == nil || !ft.DoesSkipStartConditions.IsTrue() {
		t.Errorf("doesSkipStartConditions was not read as true")
	}
	if ft.TestType == nil || ft.TestType.String() != "WithAssertion" {
		t.Errorf("testType = %v", ft.TestType)
	}
	if len(ft.FlowTestDataSources) != 1 || ft.FlowTestDataSources[0].ApexClass.String() != "FlowTestDataFactory" ||
		ft.FlowTestDataSources[0].DataSourceType.String() != "ApexClass" {
		t.Errorf("flowTestDataSources = %+v", ft.FlowTestDataSources)
	}
	if len(ft.FlowTestFlowVersions) != 2 || ft.FlowTestFlowVersions[1].FlowVersionNumber.String() != "2" {
		t.Errorf("flowTestFlowVersions = %+v", ft.FlowTestFlowVersions)
	}
	if len(ft.IsolatedObjectExternalKeys) != 1 {
		t.Fatalf("isolatedObjectExternalKeys = %+v", ft.IsolatedObjectExternalKeys)
	}
	key := ft.IsolatedObjectExternalKeys[0]
	if key.ObjectType.String() != "Account" || len(key.KeyFields) != 2 || key.KeyFields[1].FieldName.String() != "Name" {
		t.Errorf("isolatedObjectExternalKeys[0] = %+v", key)
	}

	if len(ft.TestPoints) != 2 {
		t.Fatalf("testPoints = %d, want 2", len(ft.TestPoints))
	}
	start, finish := ft.TestPoints[0], ft.TestPoints[1]
	if start.ElementApiName.String() != "Start" || finish.ElementApiName.String() != "Finish" {
		t.Errorf("test point names = %q, %q", start.ElementApiName.String(), finish.ElementApiName.String())
	}
	if len(start.Parameters) != 2 {
		t.Fatalf("start parameters = %d, want 2", len(start.Parameters))
	}
	record := start.Parameters[0]
	wantJSON := `{"fields":{"Phone":"4155551212"},"attributes":{"type":"Account"}}`
	if record.Type.String() != "InputTriggeringRecordInitial" || record.Value.JsonValue == nil || record.Value.JsonValue.String() != wantJSON {
		t.Errorf("triggering record parameter = %+v", record)
	}
	path := start.Parameters[1]
	if path.Type.String() != "ScheduledPath" || path.Value.Text != "Every_Monday" {
		t.Errorf("scheduled path parameter = %+v", path)
	}

	if len(finish.Assertions) != 1 || len(finish.Assertions[0].Conditions) != 2 {
		t.Fatalf("finish assertions = %+v", finish.Assertions)
	}
	assertion := finish.Assertions[0]
	if assertion.ErrorMessage.String() != "The task was not created." {
		t.Errorf("errorMessage = %q", assertion.ErrorMessage.String())
	}
	visited := assertion.Conditions[0]
	if visited.Operator.String() != "WasVisited" || !visited.RightValue.BooleanValue.IsTrue() {
		t.Errorf("first condition = %+v", visited)
	}
}

func TestFlowValueConvertsLiteralsAndRejectsRecordValues(t *testing.T) {
	ft := openFlowTest(t, isolatedDataTest)

	count := ft.TestPoints[1].Assertions[0].Conditions[1].RightValue
	value, ok := count.FlowValue()
	if !ok || value.NumberValue == nil || value.NumberValue.Text != "2.0" {
		t.Errorf("number value converted to %+v, ok=%v", value, ok)
	}

	record := ft.TestPoints[0].Parameters[0].Value
	if _, ok := record.FlowValue(); ok {
		t.Errorf("a jsonValue converted to a flow value")
	}
}
