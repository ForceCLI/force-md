package notificationtype

import (
	"encoding/xml"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CustomNotificationType"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type CustomNotificationType struct {
	metadata.MetadataInfo
	XMLName      xml.Name `xml:"CustomNotificationType"`
	Xmlns        string   `xml:"xmlns,attr"`
	ActionGroups []struct {
		Actions []struct {
			ActionLabel *struct {
				Text string `xml:",chardata"`
			} `xml:"actionLabel"`
			ActionName *struct {
				Text string `xml:",chardata"`
			} `xml:"actionName"`
			ActionTarget *struct {
				Text string `xml:",chardata"`
			} `xml:"actionTarget"`
			ActionType *struct {
				Text string `xml:",chardata"`
			} `xml:"actionType"`
		} `xml:"actions"`
		GroupName *struct {
			Text string `xml:",chardata"`
		} `xml:"groupName"`
	} `xml:"actionGroups"`
	CustomNotifTypeName struct {
		Text string `xml:",chardata"`
	} `xml:"customNotifTypeName"`
	Description *struct {
		Text string `xml:",chardata"`
	} `xml:"description"`
	Desktop struct {
		Text string `xml:",chardata"`
	} `xml:"desktop"`
	MasterLabel struct {
		Text string `xml:",chardata"`
	} `xml:"masterLabel"`
	Mobile struct {
		Text string `xml:",chardata"`
	} `xml:"mobile"`
	Slack *struct {
		Text string `xml:",chardata"`
	} `xml:"slack"`
}

func (c *CustomNotificationType) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *CustomNotificationType) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CustomNotificationType, error) {
	p := &CustomNotificationType{}
	return p, metadata.ParseMetadataXml(p, path)
}
