package autoResponseRules

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "AutoResponseRules"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type AutoResponseRules struct {
	metadata.MetadataInfo
	XMLName          xml.Name `xml:"AutoResponseRules"`
	Xmlns            string   `xml:"xmlns,attr"`
	AutoResponseRule []struct {
		FullName struct {
			Text string `xml:",chardata"`
		} `xml:"fullName"`
		Active struct {
			Text string `xml:",chardata"`
		} `xml:"active"`
		RuleEntry []RuleEntry `xml:"ruleEntry"`
	} `xml:"autoResponseRule"`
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

func (c *AutoResponseRules) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *AutoResponseRules) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*AutoResponseRules, error) {
	p := &AutoResponseRules{}
	return p, metadata.ParseMetadataXml(p, path)
}
