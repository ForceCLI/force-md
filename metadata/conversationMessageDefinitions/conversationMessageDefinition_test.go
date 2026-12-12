package conversationMessageDefinitions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

const notificationDefinition = `<?xml version="1.0" encoding="UTF-8"?>
<ConversationMessageDefinition xmlns="http://soap.sforce.com/2006/04/metadata" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
    <constants>
        <constantType>Primitive</constantType>
        <name>Greeting</name>
        <primitiveValues>
            <textValue>Hello</textValue>
            <type>Text</type>
        </primitiveValues>
        <valueType>Text</valueType>
    </constants>
    <contentCategory>Utility</contentCategory>
    <label>Lead_Acknowledgement</label>
    <language>en_US</language>
    <messageLayouts>
        <formatType>Text</formatType>
        <layoutItems>
            <collectionType>None</collectionType>
            <name>text</name>
            <primitiveValues>
                <formulaTemplate>Hi {!$Parameters.FirstName}, thank you &amp; welcome.</formulaTemplate>
                <type>FormulaTemplate</type>
            </primitiveValues>
        </layoutItems>
        <layoutVariant xsi:nil="true"/>
        <messageType>StaticContent</messageType>
    </messageLayouts>
    <parameters>
        <parameterType>CustomPrimitive</parameterType>
        <primitiveTypeDetails>
            <isList>false</isList>
            <isRequired>true</isRequired>
            <label>First Name</label>
            <name>FirstName</name>
            <valueType>Text</valueType>
        </primitiveTypeDetails>
    </parameters>
    <parameters>
        <parameterType>CustomPrimitive</parameterType>
        <primitiveTypeDetails>
            <isList>false</isList>
            <isRequired>false</isRequired>
            <label>Service Name</label>
            <name>ServiceName</name>
            <valueType>Text</valueType>
        </primitiveTypeDetails>
    </parameters>
    <type>Notification</type>
</ConversationMessageDefinition>
`

func openDefinition(t *testing.T) *ConversationMessageDefinition {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Lead_Acknowledgement.conversationMessageDefinition-meta.xml")
	if err := os.WriteFile(path, []byte(notificationDefinition), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return c
}

func TestOpenReadsParametersAndLayouts(t *testing.T) {
	c := openDefinition(t)
	if got := string(c.Type()); got != "ConversationMessageDefinition" {
		t.Errorf("Type = %q", got)
	}
	if c.Label.String() != "Lead_Acknowledgement" || c.Language.String() != "en_US" || c.DefinitionType.String() != "Notification" {
		t.Errorf("definition = %+v", c)
	}
	if len(c.Constants) != 1 || c.Constants[0].PrimitiveValues[0].TextValue.String() != "Hello" || c.ContentCategory.String() != "Utility" {
		t.Errorf("constants = %+v, contentCategory = %+v", c.Constants, c.ContentCategory)
	}
	if len(c.Parameters) != 2 {
		t.Fatalf("parameters = %+v", c.Parameters)
	}
	first := c.Parameters[0].PrimitiveTypeDetails
	if first.Name.String() != "FirstName" || !first.IsRequired.IsTrue() || first.IsList.IsTrue() || first.ValueType.String() != "Text" {
		t.Errorf("first parameter = %+v", first)
	}
	if second := c.Parameters[1].PrimitiveTypeDetails; second.Name.String() != "ServiceName" || second.IsRequired.IsTrue() {
		t.Errorf("second parameter = %+v", second)
	}
	if len(c.MessageLayouts) != 1 || len(c.MessageLayouts[0].LayoutItems) != 1 {
		t.Fatalf("layouts = %+v", c.MessageLayouts)
	}
	value := c.MessageLayouts[0].LayoutItems[0].PrimitiveValues[0]
	if got := value.FormulaTemplate.String(); got != "Hi {!$Parameters.FirstName}, thank you & welcome." {
		t.Errorf("formulaTemplate = %q", got)
	}
}

func TestRoundTrip(t *testing.T) {
	out, err := internal.Marshal(openDefinition(t))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != notificationDefinition {
		t.Errorf("round trip changed the definition:\n%s", out)
	}
}
