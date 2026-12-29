package assignmentRules

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "AssignmentRules"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type AssignmentRules struct {
	metadata.MetadataInfo
	XMLName        xml.Name `xml:"AssignmentRules"`
	Xmlns          string   `xml:"xmlns,attr"`
	AssignmentRule []struct {
		FullName  TextLiteral `xml:"fullName"`
		Active    TextLiteral `xml:"active"`
		RuleEntry []RuleEntry `xml:"ruleEntry"`
	} `xml:"assignmentRule"`
}

// RuleEntry is one entry of a rule, with the elements of the Metadata API's
// RuleEntry type in its order.
type RuleEntry struct {
	AssignedTo                    *TextLiteral       `xml:"assignedTo"`
	AssignedToType                *TextLiteral       `xml:"assignedToType"`
	BooleanFilter                 *TextLiteral       `xml:"booleanFilter"`
	BusinessHours                 *TextLiteral       `xml:"businessHours"`
	BusinessHoursSource           *TextLiteral       `xml:"businessHoursSource"`
	CriteriaItems                 []FilterItem       `xml:"criteriaItems"`
	DisableEscalationWhenModified *TextLiteral       `xml:"disableEscalationWhenModified"`
	EscalationAction              []EscalationAction `xml:"escalationAction"`
	EscalationStartTime           *TextLiteral       `xml:"escalationStartTime"`
	Formula                       *TextLiteral       `xml:"formula"`
	NotifyCcRecipients            *TextLiteral       `xml:"notifyCcRecipients"`
	OverrideExistingTeams         *TextLiteral       `xml:"overrideExistingTeams"`
	ReplyToEmail                  *TextLiteral       `xml:"replyToEmail"`
	SenderEmail                   *TextLiteral       `xml:"senderEmail"`
	SenderName                    *TextLiteral       `xml:"senderName"`
	Team                          []TextLiteral      `xml:"team"`
	Template                      *TextLiteral       `xml:"template"`
}

// EscalationAction is one escalation action of a rule entry
type EscalationAction struct {
	AssignedTo          *TextLiteral  `xml:"assignedTo"`
	AssignedToTemplate  *TextLiteral  `xml:"assignedToTemplate"`
	AssignedToType      *TextLiteral  `xml:"assignedToType"`
	MinutesToEscalation *TextLiteral  `xml:"minutesToEscalation"`
	NotifyCaseOwner     *TextLiteral  `xml:"notifyCaseOwner"`
	NotifyEmail         []TextLiteral `xml:"notifyEmail"`
	NotifyTo            *TextLiteral  `xml:"notifyTo"`
	NotifyToTemplate    *TextLiteral  `xml:"notifyToTemplate"`
}

// FilterItem is one criterion of a rule entry
type FilterItem struct {
	Field      TextLiteral  `xml:"field"`
	Operation  TextLiteral  `xml:"operation"`
	Value      *TextLiteral `xml:"value"`
	ValueField *TextLiteral `xml:"valueField"`
}

func (c *AssignmentRules) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *AssignmentRules) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*AssignmentRules, error) {
	p := &AssignmentRules{}
	return p, metadata.ParseMetadataXml(p, path)
}
