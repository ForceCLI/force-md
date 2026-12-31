package workflow

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "Workflow"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type Recipient struct {
	Field     *TextLiteral `xml:"field"`
	Recipient *TextLiteral `xml:"recipient"`
	Type      struct {
		Text string `xml:",chardata"`
	} `xml:"type"`
}

type Alert struct {
	FullName string `xml:"fullName"`
	CcEmails []struct {
		Text string `xml:",chardata"`
	} `xml:"ccEmails"`
	Description           *TextLiteral `xml:"description"`
	PromptTemplateVersion *TextLiteral `xml:"promptTemplateVersion"`
	Protected             *BooleanText `xml:"protected"`
	Recipients            []Recipient  `xml:"recipients"`
	SenderAddress         *TextLiteral `xml:"senderAddress"`
	SenderType            *TextLiteral `xml:"senderType"`
	Template              *TextLiteral `xml:"template"`
}

type FieldUpdate struct {
	FullName           TextLiteral  `xml:"fullName"`
	Description        *TextLiteral `xml:"description"`
	Field              TextLiteral  `xml:"field"`
	Formula            *TextLiteral `xml:"formula"`
	LiteralValue       *TextLiteral `xml:"literalValue"`
	LookupValue        *TextLiteral `xml:"lookupValue"`
	LookupValueType    *TextLiteral `xml:"lookupValueType"`
	Name               TextLiteral  `xml:"name"`
	NotifyAssignee     *BooleanText `xml:"notifyAssignee"`
	Operation          *TextLiteral `xml:"operation"`
	Protected          *BooleanText `xml:"protected"`
	ReevaluateOnChange *BooleanText `xml:"reevaluateOnChange"`
	TargetObject       *TextLiteral `xml:"targetObject"`
}

type FlowActionParameter struct {
	Name  TextLiteral  `xml:"name"`
	Value *TextLiteral `xml:"value"`
}

type FlowAction struct {
	FullName    TextLiteral           `xml:"fullName"`
	Description *TextLiteral          `xml:"description"`
	Flow        *TextLiteral          `xml:"flow"`
	FlowInputs  []FlowActionParameter `xml:"flowInputs"`
	Label       *TextLiteral          `xml:"label"`
	Language    *TextLiteral          `xml:"language"`
	Protected   *BooleanText          `xml:"protected"`
}

type FlowAutomation struct {
	FullName                    TextLiteral  `xml:"fullName"`
	ActiveOrLastInactiveVersion *TextLiteral `xml:"activeOrLastInactiveVersion"`
	ActiveOrLatestVersion       *TextLiteral `xml:"activeOrLatestVersion"`
	ActiveVersion               *TextLiteral `xml:"activeVersion"`
	FireflyGuid                 *TextLiteral `xml:"fireflyGuid"`
	IsFlowAccessEnabled         *BooleanText `xml:"isFlowAccessEnabled"`
	LatestVersion               *TextLiteral `xml:"latestVersion"`
	MasterLabel                 *TextLiteral `xml:"masterLabel"`
	MigratedFrom                *TextLiteral `xml:"migratedFrom"`
	ObjectType                  *TextLiteral `xml:"objectType"`
}

// KnowledgePublish is a knowledgePublishes element, and the send element of a
// workflow has the same elements.
type KnowledgePublish struct {
	FullName    TextLiteral  `xml:"fullName"`
	Action      *TextLiteral `xml:"action"`
	Description *TextLiteral `xml:"description"`
	Label       *TextLiteral `xml:"label"`
	Language    *TextLiteral `xml:"language"`
	Protected   *BooleanText `xml:"protected"`
}

type Notification struct {
	FullName                  TextLiteral  `xml:"fullName"`
	IsProtected               *BooleanText `xml:"isProtected"`
	MasterLabel               *TextLiteral `xml:"masterLabel"`
	NotificationType          *TextLiteral `xml:"notificationType"`
	RefObjectApiName          *TextLiteral `xml:"refObjectApiName"`
	RefObjectRecordApiName    *TextLiteral `xml:"refObjectRecordApiName"`
	RefObjectRecordIdentifier *TextLiteral `xml:"refObjectRecordIdentifier"`
	ReferenceObject           *TextLiteral `xml:"referenceObject"`
	RelatedObjectApiRef       *TextLiteral `xml:"relatedObjectApiRef"`
	Status                    *TextLiteral `xml:"status"`
	TriggerEventType          *TextLiteral `xml:"triggerEventType"`
	UsageType                 *TextLiteral `xml:"usageType"`
}

type Rule struct {
	FullName string `xml:"fullName"`
	Actions  []struct {
		Name struct {
			Text string `xml:",chardata"`
		} `xml:"name"`
		Type struct {
			Text string `xml:",chardata"`
		} `xml:"type"`
	} `xml:"actions"`
	Active        BooleanText  `xml:"active"`
	BooleanFilter *TextLiteral `xml:"booleanFilter"`
	CriteriaItems []struct {
		Field struct {
			Text string `xml:",chardata"`
		} `xml:"field"`
		Operation struct {
			Text string `xml:",chardata"`
		} `xml:"operation"`
		Value      *TextLiteral `xml:"value"`
		ValueField *TextLiteral `xml:"valueField"`
	} `xml:"criteriaItems"`
	Description                *TextLiteral `xml:"description"`
	FailedMigrationToolVersion *TextLiteral `xml:"failedMigrationToolVersion"`
	Formula                    *TextLiteral `xml:"formula"`
	TriggerType                *TextLiteral `xml:"triggerType"`
	WorkflowTimeTriggers       []struct {
		Actions []struct {
			Name struct {
				Text string `xml:",chardata"`
			} `xml:"name"`
			Type struct {
				Text string `xml:",chardata"`
			} `xml:"type"`
		} `xml:"actions"`
		OffsetFromField         *TextLiteral `xml:"offsetFromField"`
		TimeLength              *TextLiteral `xml:"timeLength"`
		WorkflowTimeTriggerUnit TextLiteral  `xml:"workflowTimeTriggerUnit"`
	} `xml:"workflowTimeTriggers"`
}

type OutboundMessage struct {
	FullName           TextLiteral   `xml:"fullName"`
	ApiVersion         TextLiteral   `xml:"apiVersion"`
	Description        *TextLiteral  `xml:"description"`
	EndpointUrl        TextLiteral   `xml:"endpointUrl"`
	Fields             []TextLiteral `xml:"fields"`
	IncludeSessionId   *BooleanText  `xml:"includeSessionId"`
	IntegrationUser    TextLiteral   `xml:"integrationUser"`
	Name               TextLiteral   `xml:"name"`
	Protected          *BooleanText  `xml:"protected"`
	UseDeadLetterQueue *TextLiteral  `xml:"useDeadLetterQueue"`
}

type Task struct {
	FullName        TextLiteral  `xml:"fullName"`
	AssignedTo      *TextLiteral `xml:"assignedTo"`
	AssignedToType  TextLiteral  `xml:"assignedToType"`
	Description     *TextLiteral `xml:"description"`
	DueDateOffset   TextLiteral  `xml:"dueDateOffset"`
	NotifyAssignee  TextLiteral  `xml:"notifyAssignee"`
	OffsetFromField *TextLiteral `xml:"offsetFromField"`
	Priority        TextLiteral  `xml:"priority"`
	Protected       *BooleanText `xml:"protected"`
	Status          TextLiteral  `xml:"status"`
	Subject         TextLiteral  `xml:"subject"`
}

type Workflow struct {
	metadata.MetadataInfo
	XMLName            xml.Name           `xml:"Workflow"`
	Xmlns              string             `xml:"xmlns,attr"`
	Alerts             []Alert            `xml:"alerts"`
	FieldUpdates       []FieldUpdate      `xml:"fieldUpdates"`
	FlowActions        []FlowAction       `xml:"flowActions"`
	FlowAutomation     []FlowAutomation   `xml:"flowAutomation"`
	KnowledgePublishes []KnowledgePublish `xml:"knowledgePublishes"`
	Notifications      []Notification     `xml:"notifications"`
	OutboundMessages   []OutboundMessage  `xml:"outboundMessages"`
	Rules              []Rule             `xml:"rules"`
	Send               []KnowledgePublish `xml:"send"`
	Tasks              []Task             `xml:"tasks"`
}

func (c *Workflow) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func Open(path string) (*Workflow, error) {
	p := &Workflow{}
	return p, metadata.ParseMetadataXml(p, path)
}

func (c *Workflow) Type() metadata.MetadataType {
	return NAME
}
