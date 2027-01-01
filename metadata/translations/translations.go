package translations

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "Translations"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// Translations is the translation of an org's components into one language,
// stored as translations/<language>.translation. Its elements are those of the
// WSDL's Translations, in the WSDL's order, and customDataTypeTranslations,
// which an org reads at API 47.0 and earlier, in its alphabetical place. An
// org declares the xsi namespace on the root element of a file that has a
// name written as <name xsi:nil="true"/>.
type Translations struct {
	metadata.MetadataInfo
	XMLName                               xml.Name                                    `xml:"Translations"`
	Xmlns                                 string                                      `xml:"xmlns,attr"`
	Xsi                                   string                                      `xml:"xmlns:xsi,attr,omitempty"`
	AiCoachAgentScnrDefs                  []AiCoachAgentScnrDefTranslation            `xml:"aiCoachAgentScnrDefs"`
	BotBlocks                             []BotBlockTranslation                       `xml:"botBlocks"`
	BotTemplates                          []BotTemplateTranslation                    `xml:"botTemplates"`
	Bots                                  []BotTranslation                            `xml:"bots"`
	ContextDefinitions                    []ContextDefinitionTranslation              `xml:"contextDefinitions"`
	ConversationMessageDefinitions        []ConversationMessageDefinitionTranslation  `xml:"conversationMessageDefinitions"`
	CustomApplications                    []CustomApplicationTranslation              `xml:"customApplications"`
	CustomDataTypeTranslations            []CustomDataTypeTranslation                 `xml:"customDataTypeTranslations"`
	CustomLabels                          []CustomLabelTranslation                    `xml:"customLabels"`
	CustomPageWebLinks                    []CustomPageWebLinkTranslation              `xml:"customPageWebLinks"`
	CustomTabs                            []CustomTabTranslation                      `xml:"customTabs"`
	DashboardComponents                   []DashboardComponentTranslation             `xml:"dashboardComponents"`
	Dashboards                            []DashboardTranslation                      `xml:"dashboards"`
	DataConnectors                        []DataConnectorTranslation                  `xml:"dataConnectors"`
	DesFieldTemplateMessages              []ExplainabilityMsgTemplateFieldTranslation `xml:"desFieldTemplateMessages"`
	FlowDefinitions                       []FlowDefinitionTranslation                 `xml:"flowDefinitions"`
	IdentityVerificationCustomFieldLabels []IdentityVerificationFieldTranslation      `xml:"identityVerificationCustomFieldLabels"`
	LifeSciConfigCategories               []LifeSciConfigCategoryTranslation          `xml:"lifeSciConfigCategories"`
	LifeSciConfigRecords                  []LifeSciConfigRecordTranslation            `xml:"lifeSciConfigRecords"`
	PipelineInspMetricConfigs             []PipelineInspMetricConfigTranslation       `xml:"pipelineInspMetricConfigs"`
	ProductSpecificationTypes             []ProductSpecificationTypeTranslation       `xml:"productSpecificationTypes"`
	Prompts                               []PromptTranslation                         `xml:"prompts"`
	QuickActions                          []GlobalQuickActionTranslation              `xml:"quickActions"`
	RecordAlertCategories                 []RecordAlertCategoryTranslation            `xml:"recordAlertCategories"`
	RecordAlertTemplates                  []RecordAlertTemplateTranslation            `xml:"recordAlertTemplates"`
	ReportAggregateTranslations           []ReportAggregateTranslation                `xml:"reportAggregateTranslations"`
	ReportBucketFieldTranslations         []ReportBucketFieldTranslation              `xml:"reportBucketFieldTranslations"`
	ReportChartTranslations               []ReportChartTranslation                    `xml:"reportChartTranslations"`
	ReportTypes                           []ReportTypeTranslation                     `xml:"reportTypes"`
	Reports                               []ReportTranslation                         `xml:"reports"`
	Scontrols                             []ScontrolTranslation                       `xml:"scontrols"`
	SvcCatalogItemAttributes              []ServiceProcessAttributeTranslation        `xml:"svcCatalogItemAttributes"`
	SvcCatalogItemGroups                  []ServiceProcessItemGroupTranslation        `xml:"svcCatalogItemGroups"`
	TimelineObjectDefinitions             []TimelineObjectDefinitionTranslation       `xml:"timelineObjectDefinitions"`
}

type AiCoachAgentScnrDefTranslation struct {
	Description  *TranslationText `xml:"description"`
	Label        *TranslationText `xml:"label"`
	Name         *NillableText    `xml:"name"`
	UserGuidance *TranslationText `xml:"userGuidance"`
}

type BotBlockTranslation struct {
	BotBlockVersions []BotBlockVersionTranslation `xml:"botBlockVersions"`
	FullName         *TextLiteral                 `xml:"fullName"`
}

type BotBlockVersionTranslation struct {
	BotDialogs []BotDialogTranslation `xml:"botDialogs"`
	FullName   *TextLiteral           `xml:"fullName"`
}

type BotDialogTranslation struct {
	BotSteps      []BotStepTranslation `xml:"botSteps"`
	DeveloperName *TextLiteral         `xml:"developerName"`
	Label         *TranslationText     `xml:"label"`
}

type BotStepTranslation struct {
	BotMessages          []BotMessageTranslation          `xml:"botMessages"`
	BotSteps             []BotStepTranslation             `xml:"botSteps"`
	BotVariableOperation *BotVariableOperationTranslation `xml:"botVariableOperation"`
	StepIdentifier       *TextLiteral                     `xml:"stepIdentifier"`
	Type                 *TextLiteral                     `xml:"type"`
}

type BotMessageTranslation struct {
	Message           *TranslationText `xml:"message"`
	MessageIdentifier *TextLiteral     `xml:"messageIdentifier"`
}

type BotVariableOperationTranslation struct {
	BotMessages                 []BotMessageTranslation          `xml:"botMessages"`
	BotQuickReplyOptions        []BotQuickReplyOptionTranslation `xml:"botQuickReplyOptions"`
	QuickReplyOptionTemplate    *TranslationText                 `xml:"quickReplyOptionTemplate"`
	RetryMessages               []BotMessageTranslation          `xml:"retryMessages"`
	SuccessMessages             []BotMessageTranslation          `xml:"successMessages"`
	Type                        *TextLiteral                     `xml:"type"`
	VariableOperationIdentifier *TextLiteral                     `xml:"variableOperationIdentifier"`
}

type BotQuickReplyOptionTranslation struct {
	LiteralValue               *TranslationText `xml:"literalValue"`
	QuickReplyOptionIdentifier *TextLiteral     `xml:"quickReplyOptionIdentifier"`
}

type BotTemplateTranslation struct {
	BotDialogs []BotDialogTranslation `xml:"botDialogs"`
	FullName   *TextLiteral           `xml:"fullName"`
}

type BotTranslation struct {
	BotVersions []BotVersionTranslation `xml:"botVersions"`
	FullName    *TextLiteral            `xml:"fullName"`
}

type BotVersionTranslation struct {
	BotDialogs []BotDialogTranslation `xml:"botDialogs"`
	FullName   *TextLiteral           `xml:"fullName"`
}

type ContextDefinitionTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type ConversationMessageDefinitionTranslation struct {
	ConstantValueTranslations []ConversationMessageConstantValueTranslation `xml:"constantValueTranslations"`
	Label                     *TranslationText                              `xml:"label"`
	Name                      *NillableText                                 `xml:"name"`
}

type ConversationMessageConstantValueTranslation struct {
	Name  *NillableText    `xml:"name"`
	Value *TranslationText `xml:"value"`
}

type CustomApplicationTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type CustomDataTypeTranslation struct {
	Components         []CustomDataTypeComponentTranslation `xml:"components"`
	CustomDataTypeName *TextLiteral                         `xml:"customDataTypeName"`
	Description        *TranslationText                     `xml:"description"`
	Label              *TranslationText                     `xml:"label"`
}

type CustomDataTypeComponentTranslation struct {
	DeveloperSuffix *TextLiteral     `xml:"developerSuffix"`
	Label           *TranslationText `xml:"label"`
}

type CustomLabelTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type CustomPageWebLinkTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type CustomTabTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type DashboardComponentTranslation struct {
	Description *TranslationText `xml:"description"`
	Footer      *TranslationText `xml:"footer"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type DashboardTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type DataConnectorTranslation struct {
	Attributes  []DataConnectorAttributeTranslation `xml:"attributes"`
	Description *TranslationText                    `xml:"description"`
	Errors      []DataConnectorErrorTranslation     `xml:"errors"`
	Help        *TranslationText                    `xml:"help"`
	Label       *TranslationText                    `xml:"label"`
	Language    *TextLiteral                        `xml:"language"`
	Name        *NillableText                       `xml:"name"`
}

type DataConnectorAttributeTranslation struct {
	ErrorMessage *TranslationText                       `xml:"errorMessage"`
	InfoMessage  *TranslationText                       `xml:"infoMessage"`
	InputLabel   *TranslationText                       `xml:"inputLabel"`
	Label        *TranslationText                       `xml:"label"`
	Name         *NillableText                          `xml:"name"`
	Options      []DataConnectorAttributeOptTranslation `xml:"options"`
}

type DataConnectorAttributeOptTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type DataConnectorErrorTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type ExplainabilityMsgTemplateFieldTranslation struct {
	Description     *TranslationText `xml:"description"`
	Label           *TranslationText `xml:"label"`
	Name            *NillableText    `xml:"name"`
	TemplateMessage *TranslationText `xml:"templateMessage"`
}

type FlowDefinitionTranslation struct {
	Flows    []FlowTranslation `xml:"flows"`
	FullName *TextLiteral      `xml:"fullName"`
	Label    *TranslationText  `xml:"label"`
}

type FlowTranslation struct {
	Choices             []FlowChoiceTranslation             `xml:"choices"`
	CustomErrorMessages []FlowCustomErrorMessageTranslation `xml:"customErrorMessages"`
	FullName            *TextLiteral                        `xml:"fullName"`
	Label               *TranslationText                    `xml:"label"`
	OrchestrationStages []FlowOrchestrationStageTranslation `xml:"orchestrationStages"`
	OrchestrationSteps  []FlowOrchestrationStepTranslation  `xml:"orchestrationSteps"`
	Screens             []FlowScreenTranslation             `xml:"screens"`
	Stages              []FlowStageTranslation              `xml:"stages"`
	TextTemplates       []FlowTextTemplateTranslation       `xml:"textTemplates"`
}

type FlowChoiceTranslation struct {
	ChoiceText *TranslationText                `xml:"choiceText"`
	Name       *NillableText                   `xml:"name"`
	UserInput  *FlowChoiceUserInputTranslation `xml:"userInput"`
}

type FlowChoiceUserInputTranslation struct {
	PromptText     *TranslationText                    `xml:"promptText"`
	ValidationRule *FlowInputValidationRuleTranslation `xml:"validationRule"`
}

type FlowInputValidationRuleTranslation struct {
	ErrorMessage *TranslationText `xml:"errorMessage"`
}

type FlowCustomErrorMessageTranslation struct {
	DeveloperName *TextLiteral     `xml:"developerName"`
	ErrorMessage  *TranslationText `xml:"errorMessage"`
	Field         *TextLiteral     `xml:"field"`
}

type FlowOrchestrationStageTranslation struct {
	Name       *NillableText    `xml:"name"`
	StageLabel *TranslationText `xml:"stageLabel"`
}

type FlowOrchestrationStepTranslation struct {
	Name      *NillableText    `xml:"name"`
	StepLabel *TranslationText `xml:"stepLabel"`
}

type FlowScreenTranslation struct {
	BackButtonLabel         *TranslationText             `xml:"backButtonLabel"`
	Fields                  []FlowScreenFieldTranslation `xml:"fields"`
	HelpText                *TranslationText             `xml:"helpText"`
	Name                    *NillableText                `xml:"name"`
	NextOrFinishButtonLabel *TranslationText             `xml:"nextOrFinishButtonLabel"`
	PauseButtonLabel        *TranslationText             `xml:"pauseButtonLabel"`
	PausedText              *TranslationText             `xml:"pausedText"`
}

type FlowScreenFieldTranslation struct {
	FieldText       *TranslationText                    `xml:"fieldText"`
	HelpText        *TranslationText                    `xml:"helpText"`
	InputParameters []FlowInputParameterTranslation     `xml:"inputParameters"`
	Name            *NillableText                       `xml:"name"`
	ValidationRule  *FlowInputValidationRuleTranslation `xml:"validationRule"`
}

type FlowInputParameterTranslation struct {
	Name  *NillableText         `xml:"name"`
	Value *FlowFerovTranslation `xml:"value"`
}

type FlowFerovTranslation struct {
	ComplexValues []FlowComplexLiteralTranslation `xml:"complexValues"`
	StringValue   *TranslationText                `xml:"stringValue"`
}

type FlowComplexLiteralTranslation struct {
	CustomAspectKey *TextLiteral     `xml:"customAspectKey"`
	Value           *TranslationText `xml:"value"`
}

type FlowStageTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type FlowTextTemplateTranslation struct {
	Name *NillableText    `xml:"name"`
	Text *TranslationText `xml:"text"`
}

type IdentityVerificationFieldTranslation struct {
	CustomFieldLabel *TranslationText `xml:"customFieldLabel"`
	Description      *TranslationText `xml:"description"`
	Label            *TranslationText `xml:"label"`
	Name             *NillableText    `xml:"name"`
}

type LifeSciConfigCategoryTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type LifeSciConfigRecordTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type PipelineInspMetricConfigTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type ProductSpecificationTypeTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type PromptTranslation struct {
	Description    *TranslationText           `xml:"description"`
	Label          *TranslationText           `xml:"label"`
	Name           *NillableText              `xml:"name"`
	PromptVersions []PromptVersionTranslation `xml:"promptVersions"`
}

type PromptVersionTranslation struct {
	ActionButtonLabel  *TranslationText `xml:"actionButtonLabel"`
	ActionButtonLink   *TranslationText `xml:"actionButtonLink"`
	Body               *TranslationText `xml:"body"`
	Description        *TranslationText `xml:"description"`
	DismissButtonLabel *TranslationText `xml:"dismissButtonLabel"`
	Header             *TranslationText `xml:"header"`
	ImageAltText       *TranslationText `xml:"imageAltText"`
	ImageLink          *TranslationText `xml:"imageLink"`
	Label              *TranslationText `xml:"label"`
	Name               *NillableText    `xml:"name"`
	StepNumber         *IntegerText     `xml:"stepNumber"`
	Title              *TranslationText `xml:"title"`
	VideoLink          *TranslationText `xml:"videoLink"`
}

type GlobalQuickActionTranslation struct {
	Aspect *TranslationText `xml:"aspect"`
	Label  *TranslationText `xml:"label"`
	Name   *NillableText    `xml:"name"`
}

type RecordAlertCategoryTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type RecordAlertTemplateTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
	Subject     *TranslationText `xml:"subject"`
}

type ReportAggregateTranslation struct {
	Label      *TranslationText `xml:"label"`
	Name       *NillableText    `xml:"name"`
	ReportName *TextLiteral     `xml:"reportName"`
}

type ReportBucketFieldTranslation struct {
	Label      *TranslationText `xml:"label"`
	Name       *NillableText    `xml:"name"`
	ReportName *TextLiteral     `xml:"reportName"`
}

type ReportChartTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type ReportTypeTranslation struct {
	Description *TranslationText               `xml:"description"`
	Label       *TranslationText               `xml:"label"`
	Name        *NillableText                  `xml:"name"`
	Sections    []ReportTypeSectionTranslation `xml:"sections"`
}

type ReportTypeSectionTranslation struct {
	Columns []ReportTypeColumnTranslation `xml:"columns"`
	Label   *TranslationText              `xml:"label"`
	Name    *NillableText                 `xml:"name"`
}

type ReportTypeColumnTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type ReportTranslation struct {
	Description *TranslationText `xml:"description"`
	Label       *TranslationText `xml:"label"`
	Name        *NillableText    `xml:"name"`
}

type ScontrolTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

type ServiceProcessAttributeTranslation struct {
	Label              *TranslationText `xml:"label"`
	Name               *NillableText    `xml:"name"`
	ServiceProcessName *TextLiteral     `xml:"serviceProcessName"`
}

type ServiceProcessItemGroupTranslation struct {
	GroupName          *TranslationText `xml:"groupName"`
	Name               *NillableText    `xml:"name"`
	ServiceProcessName *TextLiteral     `xml:"serviceProcessName"`
}

type TimelineObjectDefinitionTranslation struct {
	Label *TranslationText `xml:"label"`
	Name  *NillableText    `xml:"name"`
}

func (c *Translations) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *Translations) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*Translations, error) {
	p := &Translations{}
	return p, metadata.ParseMetadataXml(p, path)
}
