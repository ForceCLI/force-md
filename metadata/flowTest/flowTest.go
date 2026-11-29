package flowTest

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/metadata/flow"
)

const NAME = "FlowTest"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// FlowTest is a test of a record-triggered, autolaunched or Data
// Cloud-triggered flow. Its test points set the inputs at the start of the
// flow and assert on the flow's resources at its end.
type FlowTest struct {
	metadata.MetadataInfo
	XMLName                    xml.Name               `xml:"FlowTest"`
	Xmlns                      string                 `xml:"xmlns,attr"`
	Description                *TextLiteral           `xml:"description"`
	DoesCommitChanges          *BooleanText           `xml:"doesCommitChanges"`
	DoesSkipStartConditions    *BooleanText           `xml:"doesSkipStartConditions"`
	DoesTestWaitElement        *BooleanText           `xml:"doesTestWaitElement"`
	FlowApiName                TextLiteral            `xml:"flowApiName"`
	FlowTestDataSources        []DataSource           `xml:"flowTestDataSources"`
	FlowTestFlowVersions       []FlowVersion          `xml:"flowTestFlowVersions"`
	IsSubflowUseLatestFlowVer  *BooleanText           `xml:"isSubflowUseLatestFlowVer"`
	IsolatedObjectExternalKeys []IsolatedObjectExtKey `xml:"isolatedObjectExternalKeys"`
	Label                      TextLiteral            `xml:"label"`
	RunTestAsUser              *TextLiteral           `xml:"runTestAsUser"`
	TestPoints                 []TestPoint            `xml:"testPoints"`
	TestType                   *TextLiteral           `xml:"testType"`
}

// DataSource names where a test's isolated data comes from. The only
// dataSourceType is ApexClass: the records the class's test setup creates.
type DataSource struct {
	ApexClass      *TextLiteral `xml:"apexClass"`
	DataSourceType TextLiteral  `xml:"dataSourceType"`
	TestDataJson   *TextLiteral `xml:"testDataJson"`
}

type FlowVersion struct {
	FlowVersionNumber TextLiteral `xml:"flowVersionNumber"`
}

// IsolatedObjectExtKey lists the fields that identify one record of
// ObjectType in a test's isolated data.
type IsolatedObjectExtKey struct {
	KeyFields  []ExtKeyField `xml:"keyFields"`
	ObjectType TextLiteral   `xml:"objectType"`
}

type ExtKeyField struct {
	FieldName TextLiteral `xml:"fieldName"`
}

// TestPoint is the Start or the Finish of the flow. The Start point carries
// the test's parameters and the Finish point its assertions.
type TestPoint struct {
	Assertions          []Assertion  `xml:"assertions"`
	ElementApiName      TextLiteral  `xml:"elementApiName"`
	IsUseMockOutput     *BooleanText `xml:"isUseMockOutput"`
	Parameters          []Parameter  `xml:"parameters"`
	PathAfterMockOutput *TextLiteral `xml:"pathAfterMockOutput"`
}

// Assertion fails when any of its conditions is false.
type Assertion struct {
	Conditions   []Condition  `xml:"conditions"`
	ErrorMessage *TextLiteral `xml:"errorMessage"`
}

type Condition struct {
	LeftValueReference TextLiteral       `xml:"leftValueReference"`
	Operator           TextLiteral       `xml:"operator"`
	RightValue         *ReferenceOrValue `xml:"rightValue"`
}

// Parameter is an input of the Start test point: the triggering record
// (InputTriggeringRecordInitial, InputTriggeringRecordUpdated), a scheduled
// path (ScheduledPath) or an input variable (InputVariable).
type Parameter struct {
	LeftValueReference TextLiteral      `xml:"leftValueReference"`
	Type               TextLiteral      `xml:"type"`
	Value              ReferenceOrValue `xml:"value"`
}

type ReferenceOrValue struct {
	BooleanValue       *BooleanText       `xml:"booleanValue"`
	CollectionElements []ReferenceOrValue `xml:"collectionElements"`
	DateTimeValue      *TextLiteral       `xml:"dateTimeValue"`
	DateValue          *TextLiteral       `xml:"dateValue"`
	ElementReference   *TextLiteral       `xml:"elementReference"`
	// JsonValue selects a record of the isolated test data:
	// {"fields":{<key field>:<value>},"attributes":{"type":<object>}}.
	JsonValue   *TextLiteral `xml:"jsonValue"`
	NumberValue *TextLiteral `xml:"numberValue"`
	// SobjectValue is the JSON of a triggering record's field values.
	SobjectValue *TextLiteral `xml:"sobjectValue"`
	StringValue  *TextLiteral `xml:"stringValue"`
	TimeValue    *TextLiteral `xml:"timeValue"`
	// Text is the character data of a value written without a child element,
	// as the ScheduledPath parameter's value is.
	Text string `xml:",chardata"`
}

// FlowValue returns the value as a flow element value, the form a flow's own
// conditions carry. ok is false when the value holds a kind a flow value does
// not have: a JSON record, an sObject or a time.
func (v ReferenceOrValue) FlowValue() (value flow.Value, ok bool) {
	if v.JsonValue != nil || v.SobjectValue != nil || v.TimeValue != nil {
		return flow.Value{}, false
	}
	value.BooleanValue = v.BooleanValue
	value.DateTimeValue = v.DateTimeValue
	value.DateValue = v.DateValue
	value.StringValue = v.StringValue
	if v.ElementReference != nil {
		value.ElementReference = &struct {
			Text string `xml:",chardata"`
		}{Text: v.ElementReference.String()}
	}
	if v.NumberValue != nil {
		value.NumberValue = &struct {
			Text string `xml:",chardata"`
		}{Text: v.NumberValue.String()}
	}
	for _, element := range v.CollectionElements {
		converted, elementOK := element.FlowValue()
		if !elementOK {
			return flow.Value{}, false
		}
		value.CollectionElements = append(value.CollectionElements, converted)
	}
	return value, true
}

func (c *FlowTest) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *FlowTest) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*FlowTest, error) {
	p := &FlowTest{}
	return p, metadata.ParseMetadataXml(p, path)
}
