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
		RuleEntry []struct {
			BooleanFilter      *TextLiteral `xml:"booleanFilter"`
			CriteriaItems      []FilterItem `xml:"criteriaItems"`
			Formula            *TextLiteral `xml:"formula"`
			NotifyCcRecipients *TextLiteral `xml:"notifyCcRecipients"`
			ReplyToEmail       *TextLiteral `xml:"replyToEmail"`
			SenderEmail        *TextLiteral `xml:"senderEmail"`
			SenderName         *TextLiteral `xml:"senderName"`
			Template           *TextLiteral `xml:"template"`
		} `xml:"ruleEntry"`
	} `xml:"autoResponseRule"`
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
