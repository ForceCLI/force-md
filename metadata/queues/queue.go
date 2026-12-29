package queue

import (
	"encoding/xml"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "Queue"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type RoleAndSubordinates struct {
	RoleAndSubordinate []string `xml:"roleAndSubordinate"`
}

type RoleAndSubordinatesInternal struct {
	RoleAndSubordinateInternal []string `xml:"roleAndSubordinateInternal"`
}
type Roles struct {
	Role []string `xml:"role"`
}

type PublicGroups struct {
	PublicGroup []string `xml:"publicGroup"`
}

type Users struct {
	User []string `xml:"user"`
}

type SobjectTypes []SobjectType

type SobjectType struct {
	SobjectType string `xml:"sobjectType"`
}

type Queue struct {
	metadata.MetadataInfo
	XMLName     xml.Name `xml:"Queue"`
	Xmlns       string   `xml:"xmlns,attr"`
	Description *struct {
		Text string `xml:",chardata"`
	} `xml:"description"`
	DoesIncludeBosses *struct {
		Text string `xml:",chardata"`
	} `xml:"doesIncludeBosses"`
	DoesSendEmailToMembers *struct {
		Text string `xml:",chardata"`
	} `xml:"doesSendEmailToMembers"`
	Email *string `xml:"email"`
	Name  struct {
		Text string `xml:",chardata"`
	} `xml:"name"`
	QueueMembers       *QueueMembers `xml:"queueMembers"`
	QueueRoutingConfig *struct {
		Text string `xml:",chardata"`
	} `xml:"queueRoutingConfig"`
	QueueSobject SobjectTypes `xml:"queueSobject"`
}

// QueueMembers lists the roles, groups and users that are members of a queue.
type QueueMembers struct {
	PublicGroups                *PublicGroups                `xml:"publicGroups"`
	RoleAndSubordinates         *RoleAndSubordinates         `xml:"roleAndSubordinates"`
	RoleAndSubordinatesInternal *RoleAndSubordinatesInternal `xml:"roleAndSubordinatesInternal"`
	Roles                       *Roles                       `xml:"roles"`
	Users                       *Users                       `xml:"users"`
}

func (c *Queue) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *Queue) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*Queue, error) {
	p := &Queue{}
	return p, metadata.ParseMetadataXml(p, path)
}
