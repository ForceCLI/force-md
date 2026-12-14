package flow

import (
	"os"
	"path/filepath"
	"testing"
)

func openFlow(t *testing.T, contents string) *Flow {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Test_Flow.flow-meta.xml")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	f, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return f
}

const customErrorFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <customErrors>
        <description>Blocks the save outright</description>
        <name>Record_Error</name>
        <label>Record Error</label>
        <locationX>50</locationX>
        <locationY>300</locationY>
        <customErrorMessages>
            <errorMessage>The pending request must be resolved first.</errorMessage>
            <isFieldError>false</isFieldError>
        </customErrorMessages>
    </customErrors>
    <customErrors>
        <name>Field_Error</name>
        <label>Field Error</label>
        <locationX>200</locationX>
        <locationY>300</locationY>
        <connector>
            <targetReference>Mark_Pending</targetReference>
        </connector>
        <customErrorMessages>
            <errorMessage>Pick a rating.</errorMessage>
            <fieldSelection>Rating</fieldSelection>
            <isFieldError>true</isFieldError>
        </customErrorMessages>
        <customErrorMessages>
            <errorMessage>And a site.</errorMessage>
            <fieldSelection>Site</fieldSelection>
            <isFieldError>true</isFieldError>
        </customErrorMessages>
    </customErrors>
    <label>Test Flow</label>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>
`

func TestCustomErrors(t *testing.T) {
	f := openFlow(t, customErrorFlow)

	if got := len(f.CustomErrors); got != 2 {
		t.Fatalf("CustomErrors = %d, want 2", got)
	}

	recordError := f.CustomErrors[0]
	if got := recordError.Name.Text; got != "Record_Error" {
		t.Errorf("Name = %q, want Record_Error", got)
	}
	if got := recordError.Label.Text; got != "Record Error" {
		t.Errorf("Label = %q, want %q", got, "Record Error")
	}
	if got := recordError.Description.String(); got != "Blocks the save outright" {
		t.Errorf("Description = %q, want %q", got, "Blocks the save outright")
	}
	if got := len(recordError.CustomErrorMessages); got != 1 {
		t.Fatalf("Record_Error messages = %d, want 1", got)
	}
	if got := recordError.CustomErrorMessages[0].ErrorMessage.Text; got != "The pending request must be resolved first." {
		t.Errorf("ErrorMessage = %q, want %q", got, "The pending request must be resolved first.")
	}
	if recordError.CustomErrorMessages[0].IsFieldError.ToBool() {
		t.Error("IsFieldError = true, want false")
	}
	if recordError.Connector != nil {
		t.Errorf("Connector = %v, want nil for an element with no connector", recordError.Connector)
	}
	if recordError.CustomErrorMessages[0].FieldSelection != nil {
		t.Errorf("FieldSelection = %v, want nil for a record-level message", recordError.CustomErrorMessages[0].FieldSelection)
	}

	// Salesforce allows an element to report more than one message, so they
	// have to survive as separate entries rather than collapsing onto one.
	fieldError := f.CustomErrors[1]
	if got := len(fieldError.CustomErrorMessages); got != 2 {
		t.Fatalf("Field_Error messages = %d, want 2", got)
	}
	if fieldError.Description != nil {
		t.Errorf("Description = %v, want nil", fieldError.Description)
	}
	if fieldError.Connector == nil {
		t.Fatal("Connector = nil, want Mark_Pending")
	}
	if got := fieldError.Connector.TargetReference; got != "Mark_Pending" {
		t.Errorf("Connector.TargetReference = %q, want Mark_Pending", got)
	}
	for i, want := range []struct {
		message string
		field   string
	}{
		{"Pick a rating.", "Rating"},
		{"And a site.", "Site"},
	} {
		message := fieldError.CustomErrorMessages[i]
		if got := message.ErrorMessage.Text; got != want.message {
			t.Errorf("message %d ErrorMessage = %q, want %q", i, got, want.message)
		}
		if !message.IsFieldError.ToBool() {
			t.Errorf("message %d IsFieldError = false, want true", i)
		}
		if message.FieldSelection == nil {
			t.Fatalf("message %d FieldSelection = nil, want %q", i, want.field)
		}
		if got := message.FieldSelection.Text; got != want.field {
			t.Errorf("message %d FieldSelection = %q, want %q", i, got, want.field)
		}
	}
}

func TestCustomErrorsAbsent(t *testing.T) {
	f := openFlow(t, `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Test Flow</label>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>
`)

	if got := len(f.CustomErrors); got != 0 {
		t.Errorf("CustomErrors = %d, want 0", got)
	}
}

const collectionProcessorFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <collectionProcessors>
        <description>Keeps the open ones</description>
        <name>Open_Jobs</name>
        <elementSubtype>FilterCollectionProcessor</elementSubtype>
        <label>Open Jobs</label>
        <locationX>1106</locationX>
        <locationY>395</locationY>
        <assignNextValueToReference>currentItem_Open_Jobs</assignNextValueToReference>
        <collectionProcessorType>FilterCollectionProcessor</collectionProcessorType>
        <collectionReference>Get_Jobs</collectionReference>
        <conditionLogic>and</conditionLogic>
        <conditions>
            <leftValueReference>currentItem_Open_Jobs.Status__c</leftValueReference>
            <operator>EqualTo</operator>
            <rightValue>
                <stringValue>Open</stringValue>
            </rightValue>
        </conditions>
        <conditions>
            <leftValueReference>currentItem_Open_Jobs.Is_Paid__c</leftValueReference>
            <operator>EqualTo</operator>
            <rightValue>
                <booleanValue>false</booleanValue>
            </rightValue>
        </conditions>
        <connector>
            <targetReference>Next_Element</targetReference>
        </connector>
    </collectionProcessors>
    <collectionProcessors>
        <name>Sort_Jobs</name>
        <elementSubtype>SortCollectionProcessor</elementSubtype>
        <label>Sort Jobs</label>
        <locationX>842</locationX>
        <locationY>1250</locationY>
        <collectionProcessorType>SortCollectionProcessor</collectionProcessorType>
        <collectionReference>Get_Jobs</collectionReference>
        <limit>5</limit>
        <sortOptions>
            <doesPutEmptyStringAndNullFirst>false</doesPutEmptyStringAndNullFirst>
            <sortField>Is_GC__c</sortField>
            <sortOrder>Desc</sortOrder>
        </sortOptions>
        <sortOptions>
            <doesPutEmptyStringAndNullFirst>true</doesPutEmptyStringAndNullFirst>
            <sortField>Name</sortField>
            <sortOrder>Asc</sortOrder>
        </sortOptions>
    </collectionProcessors>
    <label>Test Flow</label>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>
`

func TestCollectionProcessors(t *testing.T) {
	f := openFlow(t, collectionProcessorFlow)

	if got := len(f.CollectionProcessors); got != 2 {
		t.Fatalf("CollectionProcessors = %d, want 2", got)
	}

	filter := f.CollectionProcessors[0]
	if got := filter.Name.Text; got != "Open_Jobs" {
		t.Errorf("Name = %q, want Open_Jobs", got)
	}
	if got := filter.CollectionProcessorType.Text; got != "FilterCollectionProcessor" {
		t.Errorf("CollectionProcessorType = %q, want FilterCollectionProcessor", got)
	}
	if got := filter.CollectionReference.Text; got != "Get_Jobs" {
		t.Errorf("CollectionReference = %q, want Get_Jobs", got)
	}
	if got := filter.AssignNextValueToReference.String(); got != "currentItem_Open_Jobs" {
		t.Errorf("AssignNextValueToReference = %q, want currentItem_Open_Jobs", got)
	}
	if got := filter.ConditionLogic.String(); got != "and" {
		t.Errorf("ConditionLogic = %q, want and", got)
	}
	if got := filter.Description.String(); got != "Keeps the open ones" {
		t.Errorf("Description = %q, want %q", got, "Keeps the open ones")
	}
	if got := string(filter.Connector.TargetReference); got != "Next_Element" {
		t.Errorf("Connector.TargetReference = %q, want Next_Element", got)
	}

	// A filter routinely applies more than one condition, so they have to
	// survive as separate entries rather than collapsing onto one.
	if got := len(filter.Conditions); got != 2 {
		t.Fatalf("Conditions = %d, want 2", got)
	}
	if got := filter.Conditions[0].LeftValueReference; got != "currentItem_Open_Jobs.Status__c" {
		t.Errorf("condition 0 LeftValueReference = %q, want currentItem_Open_Jobs.Status__c", got)
	}
	if got := filter.Conditions[0].Operator; got != "EqualTo" {
		t.Errorf("condition 0 Operator = %q, want EqualTo", got)
	}
	if got := filter.Conditions[0].RightValue.String(); got != "Open" {
		t.Errorf("condition 0 RightValue = %q, want Open", got)
	}
	if got := filter.Conditions[1].LeftValueReference; got != "currentItem_Open_Jobs.Is_Paid__c" {
		t.Errorf("condition 1 LeftValueReference = %q, want currentItem_Open_Jobs.Is_Paid__c", got)
	}
	if got := filter.Conditions[1].RightValue.BooleanValue.ToBool(); got {
		t.Error("condition 1 RightValue = true, want false")
	}
	if filter.Limit != nil {
		t.Errorf("Limit = %v, want nil for a filter", filter.Limit)
	}
	if got := len(filter.SortOptions); got != 0 {
		t.Errorf("SortOptions = %d, want 0 for a filter", got)
	}

	sort := f.CollectionProcessors[1]
	if got := sort.CollectionProcessorType.Text; got != "SortCollectionProcessor" {
		t.Errorf("CollectionProcessorType = %q, want SortCollectionProcessor", got)
	}
	if sort.Limit == nil {
		t.Fatal("Limit = nil, want 5")
	}
	if got := sort.Limit.Text; got != "5" {
		t.Errorf("Limit = %q, want 5", got)
	}
	if sort.Description != nil {
		t.Errorf("Description = %v, want nil", sort.Description)
	}
	if got := len(sort.Conditions); got != 0 {
		t.Errorf("Conditions = %d, want 0 for a sort", got)
	}

	// Sort levels apply in the order they appear, so order and per-level
	// options both matter.
	if got := len(sort.SortOptions); got != 2 {
		t.Fatalf("SortOptions = %d, want 2", got)
	}
	for i, want := range []struct {
		field     string
		order     string
		nullFirst bool
	}{
		{"Is_GC__c", "Desc", false},
		{"Name", "Asc", true},
	} {
		option := sort.SortOptions[i]
		if got := option.SortField.Text; got != want.field {
			t.Errorf("sort option %d SortField = %q, want %q", i, got, want.field)
		}
		if got := option.SortOrder.Text; got != want.order {
			t.Errorf("sort option %d SortOrder = %q, want %q", i, got, want.order)
		}
		if got := option.DoesPutEmptyStringAndNullFirst.ToBool(); got != want.nullFirst {
			t.Errorf("sort option %d DoesPutEmptyStringAndNullFirst = %v, want %v", i, got, want.nullFirst)
		}
	}
}

const waitFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <waits>
        <name>myWait_myRule_1</name>
        <label>myWait_myRule_1</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <defaultConnector>
            <targetReference>After_Wait</targetReference>
        </defaultConnector>
        <defaultConnectorLabel>defaultLabel</defaultConnectorLabel>
        <faultConnector>
            <targetReference>On_Fault</targetReference>
        </faultConnector>
        <timeZoneId>America/Los_Angeles</timeZoneId>
        <waitEvents>
            <name>myWaitEvent_event_0</name>
            <conditionLogic>and</conditionLogic>
            <conditions>
                <leftValueReference>postActionExecutionVariable</leftValueReference>
                <operator>EqualTo</operator>
                <rightValue>
                    <booleanValue>false</booleanValue>
                </rightValue>
            </conditions>
            <connector>
                <targetReference>Post_Wait_Decision</targetReference>
            </connector>
            <eventType>DateRefAlarmEvent</eventType>
            <inputParameters>
                <name>TimeTableColumnEnumOrId</name>
                <value>
                    <stringValue>Showing__c</stringValue>
                </value>
            </inputParameters>
            <inputParameters>
                <name>TimeOffset</name>
                <value>
                    <numberValue>24.0</numberValue>
                </value>
            </inputParameters>
            <label>myWaitEvent_event_0</label>
        </waitEvents>
        <waitEvents>
            <name>myWaitEvent_event_1</name>
            <conditionLogic>or</conditionLogic>
            <connector>
                <targetReference>Other_Path</targetReference>
            </connector>
            <eventType>AlarmEvent</eventType>
            <offset>2</offset>
            <offsetUnit>Hours</offsetUnit>
            <label>myWaitEvent_event_1</label>
        </waitEvents>
    </waits>
</Flow>`

func TestWaits(t *testing.T) {
	f := openFlow(t, waitFlow)

	if len(f.Waits) != 1 {
		t.Fatalf("Waits = %d, want 1", len(f.Waits))
	}
	w := f.Waits[0]
	if w.Name.Text != "myWait_myRule_1" {
		t.Errorf("Name = %q, want %q", w.Name.Text, "myWait_myRule_1")
	}
	if w.DefaultConnector == nil || string(w.DefaultConnector.TargetReference) != "After_Wait" {
		t.Errorf("DefaultConnector = %+v, want target After_Wait", w.DefaultConnector)
	}
	if w.FaultConnector == nil || string(w.FaultConnector.TargetReference) != "On_Fault" {
		t.Errorf("FaultConnector = %+v, want target On_Fault", w.FaultConnector)
	}
	if w.TimeZoneId == nil || w.TimeZoneId.Text != "America/Los_Angeles" {
		t.Errorf("TimeZoneId = %+v, want America/Los_Angeles", w.TimeZoneId)
	}

	if len(w.WaitEvents) != 2 {
		t.Fatalf("WaitEvents = %d, want 2", len(w.WaitEvents))
	}

	first := w.WaitEvents[0]
	if first.Name.Text != "myWaitEvent_event_0" {
		t.Errorf("event 0 Name = %q", first.Name.Text)
	}
	if first.ConditionLogic.Text != "and" {
		t.Errorf("event 0 ConditionLogic = %q, want and", first.ConditionLogic.Text)
	}
	if len(first.Conditions) != 1 {
		t.Fatalf("event 0 Conditions = %d, want 1", len(first.Conditions))
	}
	cond := first.Conditions[0]
	if cond.LeftValueReference != "postActionExecutionVariable" || cond.Operator != "EqualTo" {
		t.Errorf("event 0 condition = %+v", cond)
	}
	if cond.RightValue == nil || cond.RightValue.BooleanValue == nil || cond.RightValue.BooleanValue.ToBool() {
		t.Errorf("event 0 condition RightValue = %+v, want booleanValue false", cond.RightValue)
	}
	if first.Connector == nil || string(first.Connector.TargetReference) != "Post_Wait_Decision" {
		t.Errorf("event 0 Connector = %+v, want target Post_Wait_Decision", first.Connector)
	}
	if first.EventType.Text != "DateRefAlarmEvent" {
		t.Errorf("event 0 EventType = %q, want DateRefAlarmEvent", first.EventType.Text)
	}
	if len(first.InputParameters) != 2 {
		t.Fatalf("event 0 InputParameters = %d, want 2", len(first.InputParameters))
	}
	if first.InputParameters[0].Name.Text != "TimeTableColumnEnumOrId" ||
		first.InputParameters[0].Value == nil ||
		first.InputParameters[0].Value.StringValue == nil ||
		first.InputParameters[0].Value.StringValue.String() != "Showing__c" {
		t.Errorf("event 0 input parameter 0 = %+v", first.InputParameters[0])
	}
	if first.InputParameters[1].Name.Text != "TimeOffset" ||
		first.InputParameters[1].Value == nil ||
		first.InputParameters[1].Value.NumberValue == nil ||
		first.InputParameters[1].Value.NumberValue.Text != "24.0" {
		t.Errorf("event 0 input parameter 1 = %+v", first.InputParameters[1])
	}

	second := w.WaitEvents[1]
	if second.ConditionLogic.Text != "or" {
		t.Errorf("event 1 ConditionLogic = %q, want or", second.ConditionLogic.Text)
	}
	if len(second.Conditions) != 0 {
		t.Errorf("event 1 Conditions = %d, want 0", len(second.Conditions))
	}
	if second.EventType.Text != "AlarmEvent" {
		t.Errorf("event 1 EventType = %q, want AlarmEvent", second.EventType.Text)
	}
	if second.Offset.String() != "2" || second.OffsetUnit.String() != "Hours" {
		t.Errorf("event 1 offset = %q %q, want 2 Hours", second.Offset.String(), second.OffsetUnit.String())
	}
}

func TestWaitsAbsent(t *testing.T) {
	f := openFlow(t, `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata"></Flow>`)
	if len(f.Waits) != 0 {
		t.Errorf("Waits = %d, want 0", len(f.Waits))
	}
}

const transformFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <transforms>
        <name>Map_Records</name>
        <label>Map Records</label>
        <locationX>314</locationX>
        <locationY>863</locationY>
        <connector>
            <targetReference>Update_Records</targetReference>
        </connector>
        <dataType>SObject</dataType>
        <isCollection>true</isCollection>
        <objectType>Account</objectType>
        <scale>0</scale>
        <storeOutputAutomatically>true</storeOutputAutomatically>
        <transformValues>
            <transformValueActions>
                <outputFieldApiName>Id</outputFieldApiName>
                <transformType>Map</transformType>
                <value>
                    <elementReference>Get_Records[$EachItem].Id</elementReference>
                </value>
            </transformValueActions>
            <transformValueActions>
                <outputFieldApiName>Name</outputFieldApiName>
                <transformType>Map</transformType>
                <value>
                    <formulaDataType>String</formulaDataType>
                    <formulaExpression>{!var_Prefix} + ' - ' + {!Get_Records[$EachItem].Name}</formulaExpression>
                </value>
            </transformValueActions>
        </transformValues>
    </transforms>
    <transforms>
        <name>Email_List</name>
        <label>Email List</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <dataType>String</dataType>
        <isCollection>true</isCollection>
        <scale>0</scale>
        <storeOutputAutomatically>true</storeOutputAutomatically>
        <transformValues>
            <transformValueActions>
                <transformType>Map</transformType>
                <value>
                    <elementReference>Get_Users[$EachItem].Email</elementReference>
                </value>
            </transformValueActions>
        </transformValues>
    </transforms>
</Flow>`

func TestTransformElements(t *testing.T) {
	f := openFlow(t, transformFlow)

	if len(f.Transforms) != 2 {
		t.Fatalf("expected 2 transforms, got %d", len(f.Transforms))
	}

	records := f.Transforms[0]
	if records.Name.Text != "Map_Records" {
		t.Errorf("name = %q", records.Name.Text)
	}
	if records.Connector == nil || string(records.Connector.TargetReference) != "Update_Records" {
		t.Errorf("connector = %+v", records.Connector)
	}
	if records.DataType == nil || records.DataType.String() != "SObject" {
		t.Errorf("dataType = %+v", records.DataType)
	}
	if records.ObjectType == nil || records.ObjectType.String() != "Account" {
		t.Errorf("objectType = %+v", records.ObjectType)
	}
	if records.IsCollection == nil || !records.IsCollection.ToBool() {
		t.Errorf("isCollection = %+v", records.IsCollection)
	}
	if records.StoreOutputAutomatically == nil || !records.StoreOutputAutomatically.ToBool() {
		t.Errorf("storeOutputAutomatically = %+v", records.StoreOutputAutomatically)
	}
	if len(records.TransformValues) != 1 {
		t.Fatalf("expected 1 transformValues, got %d", len(records.TransformValues))
	}
	actions := records.TransformValues[0].TransformValueActions
	if len(actions) != 2 {
		t.Fatalf("expected 2 transformValueActions, got %d", len(actions))
	}
	if actions[0].OutputFieldApiName == nil || actions[0].OutputFieldApiName.String() != "Id" {
		t.Errorf("outputFieldApiName = %+v", actions[0].OutputFieldApiName)
	}
	if actions[0].TransformType == nil || actions[0].TransformType.String() != "Map" {
		t.Errorf("transformType = %+v", actions[0].TransformType)
	}
	if actions[0].Value == nil || actions[0].Value.ElementReference == nil ||
		actions[0].Value.ElementReference.Text != "Get_Records[$EachItem].Id" {
		t.Errorf("value = %+v", actions[0].Value)
	}
	// A mapped value may be a formula rather than a reference.
	if actions[1].Value == nil || actions[1].Value.FormulaExpression == nil ||
		actions[1].Value.FormulaExpression.String() != "{!var_Prefix} + ' - ' + {!Get_Records[$EachItem].Name}" {
		t.Errorf("formulaExpression = %+v", actions[1].Value)
	}
	if actions[1].Value.FormulaDataType == nil || actions[1].Value.FormulaDataType.String() != "String" {
		t.Errorf("formulaDataType = %+v", actions[1].Value)
	}

	// A scalar transform carries no objectType and its actions no output field.
	scalars := f.Transforms[1]
	if scalars.ObjectType != nil {
		t.Errorf("expected no objectType, got %+v", scalars.ObjectType)
	}
	if scalars.Connector != nil {
		t.Errorf("expected no connector, got %+v", scalars.Connector)
	}
	if got := scalars.TransformValues[0].TransformValueActions[0].OutputFieldApiName; got != nil {
		t.Errorf("expected no outputFieldApiName, got %+v", got)
	}
}

const literalValueFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <decisions>
        <name>Check_Cutoff</name>
        <label>Check Cutoff</label>
        <locationX>176</locationX>
        <locationY>134</locationY>
        <rules>
            <name>Before_Cutoff</name>
            <conditionLogic>and</conditionLogic>
            <conditions>
                <leftValueReference>$Record.Signed_On__c</leftValueReference>
                <operator>LessThan</operator>
                <rightValue>
                    <dateValue>2020-12-15</dateValue>
                </rightValue>
            </conditions>
            <conditions>
                <leftValueReference>$Record.CreatedDate</leftValueReference>
                <operator>LessThan</operator>
                <rightValue>
                    <dateTimeValue>2020-12-15T07:00:00.000Z</dateTimeValue>
                </rightValue>
            </conditions>
            <label>Before Cutoff</label>
        </rules>
    </decisions>
    <recordCreates>
        <name>Create_Record</name>
        <label>Create Record</label>
        <locationX>176</locationX>
        <locationY>242</locationY>
        <inputAssignments>
            <field>Name</field>
            <value>
                <stringValue>Literal</stringValue>
            </value>
        </inputAssignments>
        <inputAssignments>
            <field>Signed_On__c</field>
            <value>
                <dateValue>2021-03-04</dateValue>
            </value>
        </inputAssignments>
        <inputAssignments>
            <field>Signed_At__c</field>
            <value>
                <dateTimeValue>2021-03-04T09:30:00.000Z</dateTimeValue>
            </value>
        </inputAssignments>
        <inputAssignments>
            <field>Amount__c</field>
            <value>
                <numberValue>7.25</numberValue>
            </value>
        </inputAssignments>
        <inputAssignments>
            <field>Active__c</field>
            <value>
                <booleanValue>true</booleanValue>
            </value>
        </inputAssignments>
        <object>Agreement__c</object>
    </recordCreates>
    <label>Test Flow</label>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>`

func TestDateValueCondition(t *testing.T) {
	f := openFlow(t, literalValueFlow)

	if len(f.Decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(f.Decisions))
	}
	conditions := f.Decisions[0].Rules[0].Conditions
	if len(conditions) != 2 {
		t.Fatalf("expected 2 conditions, got %d", len(conditions))
	}
	if got := conditions[0].RightValue; got == nil || got.DateValue == nil || got.DateValue.String() != "2020-12-15" {
		t.Errorf("dateValue = %+v", got)
	}
	if got := conditions[1].RightValue; got == nil || got.DateTimeValue == nil || got.DateTimeValue.String() != "2020-12-15T07:00:00.000Z" {
		t.Errorf("dateTimeValue = %+v", got)
	}
}

// A Create Records input assignment carries the same value forms every other
// element does: a record created with a date, datetime or number literal must
// not lose it.
func TestRecordCreateInputAssignmentValues(t *testing.T) {
	f := openFlow(t, literalValueFlow)

	if len(f.RecordCreates) != 1 {
		t.Fatalf("expected 1 recordCreates, got %d", len(f.RecordCreates))
	}
	assignments := f.RecordCreates[0].InputAssignments
	if len(assignments) != 5 {
		t.Fatalf("expected 5 inputAssignments, got %d", len(assignments))
	}
	if got := assignments[0].Value; got == nil || got.StringValue == nil || got.StringValue.String() != "Literal" {
		t.Errorf("stringValue = %+v", got)
	}
	if got := assignments[1].Value; got == nil || got.DateValue == nil || got.DateValue.String() != "2021-03-04" {
		t.Errorf("dateValue = %+v", got)
	}
	if got := assignments[2].Value; got == nil || got.DateTimeValue == nil || got.DateTimeValue.String() != "2021-03-04T09:30:00.000Z" {
		t.Errorf("dateTimeValue = %+v", got)
	}
	if got := assignments[3].Value; got == nil || got.NumberValue == nil || got.NumberValue.Text != "7.25" {
		t.Errorf("numberValue = %+v", got)
	}
	if got := assignments[4].Value; got == nil || got.BooleanValue == nil || !got.BooleanValue.ToBool() {
		t.Errorf("booleanValue = %+v", got)
	}
}

const stagedFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <customProperties>
        <name>ScreenProgressIndicator</name>
        <value>
            <stringValue>{&quot;location&quot;:&quot;top&quot;,&quot;type&quot;:&quot;path&quot;}</stringValue>
        </value>
    </customProperties>
    <label>Staged Flow</label>
    <processType>Flow</processType>
    <screens>
        <name>Screen_Identity</name>
        <label>Identity</label>
        <connector>
            <targetReference>Screen_Referral</targetReference>
        </connector>
        <stageReference>
            <elementReference>Stage_Identity</elementReference>
        </stageReference>
    </screens>
    <screens>
        <name>Screen_Referral</name>
        <label>Referral</label>
    </screens>
    <stages>
        <name>Stage_Referral</name>
        <isActive>true</isActive>
        <label>Referral</label>
        <stageOrder>2</stageOrder>
    </stages>
    <stages>
        <description>The first stage</description>
        <name>Stage_Identity</name>
        <isActive>false</isActive>
        <label>Identity</label>
        <stageOrder>1</stageOrder>
    </stages>
    <status>Active</status>
</Flow>
`

func TestStagesAndScreenProgressIndicator(t *testing.T) {
	f := openFlow(t, stagedFlow)

	if got := len(f.Stages); got != 2 {
		t.Fatalf("Stages = %d, want 2", got)
	}
	referral := f.Stages[0]
	if got := referral.Name; got != "Stage_Referral" {
		t.Errorf("Name = %q, want Stage_Referral", got)
	}
	if !referral.IsActive.ToBool() {
		t.Error("Stage_Referral IsActive = false, want true")
	}
	if got := referral.Label.Text; got != "Referral" {
		t.Errorf("Label = %q, want Referral", got)
	}
	if got := referral.StageOrder.Text; got != "2" {
		t.Errorf("StageOrder = %q, want 2", got)
	}
	identity := f.Stages[1]
	if identity.IsActive.ToBool() {
		t.Error("Stage_Identity IsActive = true, want false")
	}
	if got := identity.Description.String(); got != "The first stage" {
		t.Errorf("Description = %q, want %q", got, "The first stage")
	}

	if got := len(f.CustomProperties); got != 1 {
		t.Fatalf("CustomProperties = %d, want 1", got)
	}
	property := f.CustomProperties[0]
	if got := property.Name.Text; got != "ScreenProgressIndicator" {
		t.Errorf("property Name = %q, want ScreenProgressIndicator", got)
	}
	if property.Value == nil || property.Value.StringValue == nil {
		t.Fatal("property StringValue missing")
	}
	// The stringValue is an innerxml TextLiteral: Text keeps the entities
	// raw, and String() decodes them to the JSON the property carries.
	want := `{"location":"top","type":"path"}`
	if got := property.Value.StringValue.String(); got != want {
		t.Errorf("property value = %q, want %q", got, want)
	}

	if got := len(f.Screens); got != 2 {
		t.Fatalf("Screens = %d, want 2", got)
	}
	withStage := f.Screens[0]
	if withStage.StageReference == nil {
		t.Fatal("Screen_Identity StageReference missing")
	}
	if got := withStage.StageReference.ElementReference.Text; got != "Stage_Identity" {
		t.Errorf("StageReference = %q, want Stage_Identity", got)
	}
	if f.Screens[1].StageReference != nil {
		t.Errorf("Screen_Referral StageReference = %+v, want nil", f.Screens[1].StageReference)
	}
}

func TestStagesAbsent(t *testing.T) {
	f := openFlow(t, customErrorFlow)
	if got := len(f.Stages); got != 0 {
		t.Errorf("Stages = %d, want 0", got)
	}
	if got := len(f.CustomProperties); got != 0 {
		t.Errorf("CustomProperties = %d, want 0", got)
	}
}

const orchestratedStageFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
    <apiVersion>66.0</apiVersion>
    <label>Approval Process</label>
    <orchestratedStages>
        <description>First stage</description>
        <name>Approval_Stage</name>
        <label>Approval Stage</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <connector>
            <targetReference>Is_Approved</targetReference>
        </connector>
        <exitConditionLogic>and</exitConditionLogic>
        <stageSteps>
            <name>Submit_to_Owner</name>
            <actionName>standard_approvals__EvaluateApproval</actionName>
            <actionType>stepApproval</actionType>
            <assignees>
                <assignee>
                    <elementReference>$Record.Owner.Username</elementReference>
                </assignee>
                <assigneeType>User</assigneeType>
            </assignees>
            <canAssigneeEdit>true</canAssigneeEdit>
            <entryConditionLogic>and</entryConditionLogic>
            <exitConditionLogic>and</exitConditionLogic>
            <inputParameters>
                <name>ActionInput__RecordId</name>
                <value>
                    <elementReference>$Record.Id</elementReference>
                </value>
            </inputParameters>
            <label>Submit to Owner</label>
            <outputConfigParams>
                <name>approvalDecision</name>
                <value xsi:nil="true"/>
            </outputConfigParams>
            <requiresAsyncProcessing>false</requiresAsyncProcessing>
            <runAsUser>false</runAsUser>
            <shouldLock>true</shouldLock>
            <stepSubtype>ApprovalStep</stepSubtype>
        </stageSteps>
        <stageSteps>
            <name>Mark_Reviewed</name>
            <actionName>Set_Description</actionName>
            <actionType>stepBackground</actionType>
            <entryConditionLogic>and</entryConditionLogic>
            <entryConditions>
                <conditionType>EntryCondition</conditionType>
                <leftValueReference>Submit_to_Owner.Status</leftValueReference>
                <operator>EqualTo</operator>
                <rightValue>
                    <stringValue>Completed</stringValue>
                </rightValue>
            </entryConditions>
            <inputParameters>
                <name>description</name>
                <value>
                    <stringValue>reviewed</stringValue>
                </value>
            </inputParameters>
            <label>Mark Reviewed</label>
            <stepSubtype>BackgroundStep</stepSubtype>
        </stageSteps>
    </orchestratedStages>
    <orchestratedStages>
        <name>Recall</name>
        <label>Recall Path Stage</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <exitConditionLogic>and</exitConditionLogic>
    </orchestratedStages>
    <processType>ApprovalWorkflow</processType>
    <start>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <connector>
            <targetReference>Approval_Stage</targetReference>
        </connector>
        <object>Account</object>
        <recordTriggerType>Update</recordTriggerType>
        <scheduledPaths>
            <connector>
                <targetReference>Recall</targetReference>
            </connector>
            <pathType>ApprovalRecall</pathType>
        </scheduledPaths>
        <triggerType>RecordAfterSave</triggerType>
    </start>
    <status>Active</status>
</Flow>`

func TestOrchestratedStages(t *testing.T) {
	f := openFlow(t, orchestratedStageFlow)

	if len(f.OrchestratedStages) != 2 {
		t.Fatalf("OrchestratedStages = %d, want 2", len(f.OrchestratedStages))
	}
	stage := f.OrchestratedStages[0]
	if string(stage.Name) != "Approval_Stage" || stage.Label.Text != "Approval Stage" {
		t.Errorf("stage 0 = %q / %q", stage.Name, stage.Label.Text)
	}
	if stage.Description == nil || stage.Description.String() != "First stage" {
		t.Errorf("stage 0 Description = %+v", stage.Description)
	}
	if stage.Connector == nil || string(stage.Connector.TargetReference) != "Is_Approved" {
		t.Errorf("stage 0 Connector = %+v, want target Is_Approved", stage.Connector)
	}
	if stage.ExitConditionLogic == nil || stage.ExitConditionLogic.String() != "and" {
		t.Errorf("stage 0 ExitConditionLogic = %+v", stage.ExitConditionLogic)
	}
	if len(stage.StageSteps) != 2 {
		t.Fatalf("stage 0 StageSteps = %d, want 2", len(stage.StageSteps))
	}

	approval := stage.StageSteps[0]
	if string(approval.Name) != "Submit_to_Owner" || approval.Label.Text != "Submit to Owner" {
		t.Errorf("step 0 = %q / %q", approval.Name, approval.Label.Text)
	}
	if approval.ActionName.Text != "standard_approvals__EvaluateApproval" || approval.ActionType != "stepApproval" {
		t.Errorf("step 0 action = %q / %q", approval.ActionName.Text, approval.ActionType)
	}
	if approval.StepSubtype == nil || approval.StepSubtype.String() != "ApprovalStep" {
		t.Errorf("step 0 StepSubtype = %+v", approval.StepSubtype)
	}
	if len(approval.Assignees) != 1 {
		t.Fatalf("step 0 Assignees = %d, want 1", len(approval.Assignees))
	}
	assignee := approval.Assignees[0]
	if assignee.AssigneeType.Text != "User" {
		t.Errorf("step 0 AssigneeType = %q", assignee.AssigneeType.Text)
	}
	if assignee.Assignee == nil || assignee.Assignee.ElementReference == nil || assignee.Assignee.ElementReference.Text != "$Record.Owner.Username" {
		t.Errorf("step 0 Assignee = %+v", assignee.Assignee)
	}
	if approval.ShouldLock == nil || !approval.ShouldLock.ToBool() {
		t.Errorf("step 0 ShouldLock = %+v, want true", approval.ShouldLock)
	}
	if approval.CanAssigneeEdit == nil || !approval.CanAssigneeEdit.ToBool() {
		t.Errorf("step 0 CanAssigneeEdit = %+v, want true", approval.CanAssigneeEdit)
	}
	if approval.RequiresAsyncProcessing == nil || approval.RequiresAsyncProcessing.ToBool() {
		t.Errorf("step 0 RequiresAsyncProcessing = %+v, want false", approval.RequiresAsyncProcessing)
	}
	if len(approval.InputParameters) != 1 || approval.InputParameters[0].Name.Text != "ActionInput__RecordId" ||
		approval.InputParameters[0].Value == nil || approval.InputParameters[0].Value.ElementReference == nil ||
		approval.InputParameters[0].Value.ElementReference.Text != "$Record.Id" {
		t.Errorf("step 0 InputParameters = %+v", approval.InputParameters)
	}
	if len(approval.OutputConfigParams) != 1 || approval.OutputConfigParams[0].Name.Text != "approvalDecision" {
		t.Errorf("step 0 OutputConfigParams = %+v", approval.OutputConfigParams)
	}

	background := stage.StageSteps[1]
	if background.ActionType != "stepBackground" || background.ActionName.Text != "Set_Description" {
		t.Errorf("step 1 action = %q / %q", background.ActionName.Text, background.ActionType)
	}
	if background.EntryConditionLogic == nil || background.EntryConditionLogic.String() != "and" {
		t.Errorf("step 1 EntryConditionLogic = %+v", background.EntryConditionLogic)
	}
	if len(background.EntryConditions) != 1 {
		t.Fatalf("step 1 EntryConditions = %d, want 1", len(background.EntryConditions))
	}
	cond := background.EntryConditions[0]
	if cond.ConditionType == nil || cond.ConditionType.String() != "EntryCondition" {
		t.Errorf("step 1 condition ConditionType = %+v", cond.ConditionType)
	}
	if cond.LeftValueReference != "Submit_to_Owner.Status" || cond.Operator != "EqualTo" {
		t.Errorf("step 1 condition = %+v", cond)
	}
	if cond.RightValue == nil || cond.RightValue.StringValue == nil || cond.RightValue.StringValue.String() != "Completed" {
		t.Errorf("step 1 condition RightValue = %+v", cond.RightValue)
	}
	if len(background.InputParameters) != 1 || background.InputParameters[0].Value == nil ||
		background.InputParameters[0].Value.StringValue == nil || background.InputParameters[0].Value.StringValue.String() != "reviewed" {
		t.Errorf("step 1 InputParameters = %+v", background.InputParameters)
	}

	recall := f.OrchestratedStages[1]
	if string(recall.Name) != "Recall" || len(recall.StageSteps) != 0 || recall.Connector != nil {
		t.Errorf("stage 1 = %+v", recall)
	}
	if f.Start == nil || len(f.Start.ScheduledPaths) != 1 || f.Start.ScheduledPaths[0].PathType == nil ||
		*f.Start.ScheduledPaths[0].PathType != "ApprovalRecall" ||
		string(f.Start.ScheduledPaths[0].Connector.TargetReference) != "Recall" {
		t.Errorf("Start scheduled paths = %+v", f.Start)
	}
}

func TestOrchestratedStagesAbsent(t *testing.T) {
	f := openFlow(t, waitFlow)
	if len(f.OrchestratedStages) != 0 {
		t.Errorf("OrchestratedStages = %d, want 0", len(f.OrchestratedStages))
	}
}

// A loop can name the variable that holds its current item, the form flows
// used before the loop element itself became the current item.
func TestLoopAssignNextValueToReference(t *testing.T) {
	f := openFlow(t, `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Test Flow</label>
    <loops>
        <name>Loop_Contacts</name>
        <label>Loop Contacts</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <assignNextValueToReference>currentItem</assignNextValueToReference>
        <collectionReference>Get_Contacts</collectionReference>
        <iterationOrder>Asc</iterationOrder>
    </loops>
    <loops>
        <name>Loop_Accounts</name>
        <label>Loop Accounts</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <collectionReference>Get_Accounts</collectionReference>
        <iterationOrder>Asc</iterationOrder>
    </loops>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>
`)

	if got := len(f.Loops); got != 2 {
		t.Fatalf("Loops = %d, want 2", got)
	}
	if ref := f.Loops[0].AssignNextValueToReference; ref == nil || ref.Text != "currentItem" {
		t.Errorf("Loop_Contacts AssignNextValueToReference = %v, want currentItem", ref)
	}
	if ref := f.Loops[1].AssignNextValueToReference; ref != nil {
		t.Errorf("Loop_Accounts AssignNextValueToReference = %q, want absent", ref.Text)
	}
}

const collectionElementsFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <actionCalls>
        <name>Send_Email</name>
        <label>Send Email</label>
        <actionName>emailSimple</actionName>
        <actionType>emailSimple</actionType>
        <inputParameters>
            <name>recipientAddresses</name>
            <value>
                <collectionElements>
                    <elementReference>varToAddress</elementReference>
                </collectionElements>
                <collectionElements>
                    <stringValue>second@example.com</stringValue>
                </collectionElements>
            </value>
        </inputParameters>
    </actionCalls>
    <label>Collection Elements Flow</label>
    <processType>AutoLaunchedFlow</processType>
    <status>Active</status>
</Flow>
`

func TestCollectionElementsValue(t *testing.T) {
	f := openFlow(t, collectionElementsFlow)

	if len(f.ActionCalls) != 1 || len(f.ActionCalls[0].InputParameters) != 1 {
		t.Fatalf("expected 1 action with 1 input parameter, got %+v", f.ActionCalls)
	}
	value := f.ActionCalls[0].InputParameters[0].Value
	if value == nil || len(value.CollectionElements) != 2 {
		t.Fatalf("collectionElements = %+v", value)
	}
	if got := value.CollectionElements[0].ElementReference; got == nil || got.Text != "varToAddress" {
		t.Errorf("first element = %+v", value.CollectionElements[0])
	}
	if got := value.CollectionElements[1].StringValue; got == nil || got.String() != "second@example.com" {
		t.Errorf("second element = %+v", value.CollectionElements[1])
	}
}

func TestApexValue(t *testing.T) {
	f := openFlow(t, `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <actionCalls>
        <name>Send_Sms</name>
        <actionName>sendConversationMessages</actionName>
        <actionType>sendConversationMessages</actionType>
        <inputParameters>
            <name>messagingDefinitionInputParameters</name>
            <value>
                <apexValue>[{&quot;name&quot;: &quot;FirstName&quot;, &quot;textValue&quot;: &quot;{!FirstName}&quot;}]</apexValue>
            </value>
        </inputParameters>
    </actionCalls>
</Flow>
`)
	value := f.ActionCalls[0].InputParameters[0].Value
	if value == nil || value.ApexValue == nil {
		t.Fatalf("apexValue not read: %+v", value)
	}
	if got, want := value.ApexValue.String(), `[{"name": "FirstName", "textValue": "{!FirstName}"}]`; got != want {
		t.Errorf("apexValue = %q, want %q", got, want)
	}
}
