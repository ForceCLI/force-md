package conversationMessageDefinitions

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "ConversationMessageDefinition"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// ConversationMessageDefinition is a messaging component: the content of a
// message sent to messaging end users, and the parameters a sender supplies
// for it. The Send Conversation Messages action names it by its file name.
type ConversationMessageDefinition struct {
	metadata.MetadataInfo
	XMLName          xml.Name                             `xml:"ConversationMessageDefinition"`
	Xmlns            string                               `xml:"xmlns,attr"`
	Xsi              string                               `xml:"xmlns:xsi,attr,omitempty"`
	Constants        []ConversationMessageConstant        `xml:"constants"`
	ContentCategory  *TextLiteral                         `xml:"contentCategory"`
	Description      *TextLiteral                         `xml:"description"`
	Label            *TextLiteral                         `xml:"label"`
	Language         *TextLiteral                         `xml:"language"`
	MessageHandlers  []ConversationMessageHandler         `xml:"messageHandlers"`
	MessageLayouts   []ConversationMessageLayout          `xml:"messageLayouts"`
	OptionsParameter *ConversationMessageOptionsParameter `xml:"optionsParameter"`
	Parameters       []ConversationMessageParameter       `xml:"parameters"`
	DefinitionType   *TextLiteral                         `xml:"type"`
}

type ConversationMessageConstant struct {
	CompositeValues []ConversationMessageConstantCompositeValue `xml:"compositeValues"`
	ConstantType    *TextLiteral                                `xml:"constantType"`
	Label           *TextLiteral                                `xml:"label"`
	Name            *TextLiteral                                `xml:"name"`
	PrimitiveValues []ConversationMessageConstantPrimitiveValue `xml:"primitiveValues"`
	ValueType       *TextLiteral                                `xml:"valueType"`
}

type ConversationMessageConstantCompositeValue struct {
	ConstantItems []ConversationMessageConstant `xml:"constantItems"`
	Identifier    *TextLiteral                  `xml:"identifier"`
}

type ConversationMessageConstantPrimitiveValue struct {
	ContentAssetName *TextLiteral `xml:"contentAssetName"`
	TextValue        *TextLiteral `xml:"textValue"`
	Type             *TextLiteral `xml:"type"`
	UrlValue         *TextLiteral `xml:"urlValue"`
}

type ConversationMessageHandler struct {
	ActiveRequestDurationMinutes *IntegerText `xml:"activeRequestDurationMinutes"`
	HandlerName                  *TextLiteral `xml:"handlerName"`
	HandlerType                  *TextLiteral `xml:"handlerType"`
}

type ConversationMessageLayout struct {
	ExternalTemplates []ConvMsgExternalTemplateVersion `xml:"externalTemplates"`
	FormatType        *TextLiteral                     `xml:"formatType"`
	LayoutItems       []ConversationMessageLayoutItem  `xml:"layoutItems"`
	LayoutVariant     *NillableText                    `xml:"layoutVariant"`
	MessageType       *TextLiteral                     `xml:"messageType"`
}

type ConvMsgExternalTemplateVersion struct {
	AccountIdentifier         *TextLiteral `xml:"accountIdentifier"`
	AccountName               *TextLiteral `xml:"accountName"`
	ErrorCode                 *TextLiteral `xml:"errorCode"`
	ErrorMessage              *TextLiteral `xml:"errorMessage"`
	ExternalConfigJson        *TextLiteral `xml:"externalConfigJson"`
	HeaderAssetHandle         *TextLiteral `xml:"headerAssetHandle"`
	Language                  *TextLiteral `xml:"language"`
	LayoutJson                *TextLiteral `xml:"layoutJson"`
	RejectionReason           *TextLiteral `xml:"rejectionReason"`
	Status                    *TextLiteral `xml:"status"`
	TemplateName              *TextLiteral `xml:"templateName"`
	TemplateVersionIdentifier *TextLiteral `xml:"templateVersionIdentifier"`
	Type                      *TextLiteral `xml:"type"`
}

type ConversationMessageLayoutItem struct {
	CollectionType  *TextLiteral                              `xml:"collectionType"`
	CompositeValues []ConversationMessageLayoutCompositeValue `xml:"compositeValues"`
	Name            *TextLiteral                              `xml:"name"`
	PrimitiveValues []ConversationMessageLayoutPrimitiveValue `xml:"primitiveValues"`
}

type ConversationMessageLayoutCompositeValue struct {
	CompositeTypeName    *TextLiteral                    `xml:"compositeTypeName"`
	LayoutItems          []ConversationMessageLayoutItem `xml:"layoutItems"`
	ValueSourceReference *TextLiteral                    `xml:"valueSourceReference"`
}

type ConversationMessageLayoutPrimitiveValue struct {
	ContentAssetName     *TextLiteral                    `xml:"contentAssetName"`
	FieldName            *TextLiteral                    `xml:"fieldName"`
	FormulaTemplate      *TextLiteral                    `xml:"formulaTemplate"`
	LiteralValue         *TextLiteral                    `xml:"literalValue"`
	LongLiteralValue     *TextLiteral                    `xml:"longLiteralValue"`
	MergeFields          []ConversationMessageMergeField `xml:"mergeFields"`
	Type                 *TextLiteral                    `xml:"type"`
	ValueFormula         *TextLiteral                    `xml:"valueFormula"`
	ValueSourceReference *TextLiteral                    `xml:"valueSourceReference"`
}

type ConversationMessageMergeField struct {
	FormulaTemplate      *TextLiteral `xml:"formulaTemplate"`
	MergeFieldType       *TextLiteral `xml:"mergeFieldType"`
	Name                 *TextLiteral `xml:"name"`
	ValueSourceReference *TextLiteral `xml:"valueSourceReference"`
}

type ConversationMessageOptionsParameter struct {
	CompositeTypeDetails *ConversationMessageParameterCompositeDetails `xml:"compositeTypeDetails"`
	OptionsParameterType *TextLiteral                                  `xml:"optionsParameterType"`
	PrimitiveTypeDetails *ConversationMessageParameterPrimitiveDetails `xml:"primitiveTypeDetails"`
}

// ConversationMessageParameter is a value the sender supplies, named by the
// name of its type details.
type ConversationMessageParameter struct {
	CompositeTypeDetails *ConversationMessageParameterCompositeDetails `xml:"compositeTypeDetails"`
	ParameterType        *TextLiteral                                  `xml:"parameterType"`
	PrimitiveTypeDetails *ConversationMessageParameterPrimitiveDetails `xml:"primitiveTypeDetails"`
}

type ConversationMessageParameterCompositeDetails struct {
	CompositeChildItems []ConversationMessageParameterCompositeDetails `xml:"compositeChildItems"`
	IsList              *BooleanText                                   `xml:"isList"`
	IsRequired          *BooleanText                                   `xml:"isRequired"`
	Label               *TextLiteral                                   `xml:"label"`
	MaxListItems        *IntegerText                                   `xml:"maxListItems"`
	Name                *TextLiteral                                   `xml:"name"`
	PrimitiveChildItems []ConversationMessageParameterPrimitiveDetails `xml:"primitiveChildItems"`
}

type ConversationMessageParameterPrimitiveDetails struct {
	IsList       *BooleanText `xml:"isList"`
	IsRequired   *BooleanText `xml:"isRequired"`
	Label        *TextLiteral `xml:"label"`
	MaxListItems *IntegerText `xml:"maxListItems"`
	Name         *TextLiteral `xml:"name"`
	SobjectType  *TextLiteral `xml:"sobjectType"`
	ValueType    *TextLiteral `xml:"valueType"`
}

func (c *ConversationMessageDefinition) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *ConversationMessageDefinition) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*ConversationMessageDefinition, error) {
	c := &ConversationMessageDefinition{}
	return c, metadata.ParseMetadataXml(c, path)
}
