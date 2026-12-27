package profile

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/metadata/permissionset"
)

const NAME = "Profile"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type ApplicationVisibilityList []ApplicationVisibility

type AgentAccessList []AgentAccess

type CategoryGroupVisibilityList []CategoryGroupVisibility

type GenComputingSummaryDefAccessList []GenComputingSummaryDefAccess

type ProfileActionOverrideList []ProfileActionOverride

type ServicePresenceStatusAccessList []ServicePresenceStatusAccess

type TabVisibilityList []TabVisibility

type LayoutAssignmentList []LayoutAssignment

type LoginFlowsList []LoginFlow

type LoginIpRangeList []LoginIpRange

type TabVisibility struct {
	Tab        string `xml:"tab"`
	Visibility string `xml:"visibility"`
}

type LayoutAssignment struct {
	Layout     string      `xml:"layout"`
	RecordType *RecordType `xml:"recordType"`
}

type LoginFlow struct {
	Flow                *string     `xml:"flow"`
	FlowType            string      `xml:"flowType"`
	FriendlyName        string      `xml:"friendlyName"`
	UILoginFlowType     string      `xml:"uiLoginFlowType"`
	UseLightningRuntime BooleanText `xml:"useLightningRuntime"`
	VFFlowPage          *string     `xml:"vfFlowPage"`
	VFFlowPageTitle     *string     `xml:"vfFlowPageTitle"`
}

type LoginIpRange struct {
	Description  string `xml:"description,omitempty"`
	EndAddress   string `xml:"endAddress"`
	StartAddress string `xml:"startAddress"`
}

// LoginHours holds the minutes after midnight between which the users of a
// profile can log in on each day. A day without them has no limit.
type LoginHours struct {
	FridayEnd      *string `xml:"fridayEnd"`
	FridayStart    *string `xml:"fridayStart"`
	MondayEnd      *string `xml:"mondayEnd"`
	MondayStart    *string `xml:"mondayStart"`
	SaturdayEnd    *string `xml:"saturdayEnd"`
	SaturdayStart  *string `xml:"saturdayStart"`
	SundayEnd      *string `xml:"sundayEnd"`
	SundayStart    *string `xml:"sundayStart"`
	ThursdayEnd    *string `xml:"thursdayEnd"`
	ThursdayStart  *string `xml:"thursdayStart"`
	TuesdayEnd     *string `xml:"tuesdayEnd"`
	TuesdayStart   *string `xml:"tuesdayStart"`
	WednesdayEnd   *string `xml:"wednesdayEnd"`
	WednesdayStart *string `xml:"wednesdayStart"`
}

type AgentAccess struct {
	AgentName string      `xml:"agentName"`
	Enabled   BooleanText `xml:"enabled"`
}

type CategoryGroupVisibility struct {
	DataCategories    []string `xml:"dataCategories"`
	DataCategoryGroup string   `xml:"dataCategoryGroup"`
	Visibility        string   `xml:"visibility"`
}

type GenComputingSummaryDefAccess struct {
	ConfigName string      `xml:"configName"`
	Enabled    BooleanText `xml:"enabled"`
}

type ProfileActionOverride struct {
	ActionName        string  `xml:"actionName"`
	Content           *string `xml:"content"`
	FormFactor        string  `xml:"formFactor"`
	PageOrSobjectType string  `xml:"pageOrSobjectType"`
	RecordType        *string `xml:"recordType"`
	Type              string  `xml:"type"`
}

type ServicePresenceStatusAccess struct {
	Enabled               BooleanText `xml:"enabled"`
	ServicePresenceStatus string      `xml:"servicePresenceStatus"`
}

type ApplicationVisibility struct {
	Application string      `xml:"application"`
	Default     BooleanText `xml:"default"`
	Visible     BooleanText `xml:"visible"`
}

func (av ApplicationVisibility) GetName() string {
	return av.Application
}

type RecordTypeVisibility struct {
	Default              BooleanText  `xml:"default"`
	PersonAccountDefault *BooleanText `xml:"personAccountDefault"`
	permissionset.RecordTypeVisibility
}

type RecordTypeVisibilityList []RecordTypeVisibility

type RecordType struct {
	Text string `xml:",chardata"`
}

type FieldName struct {
	Text string `xml:",chardata"`
}

type PermissionName struct {
	Text string `xml:",chardata"`
}

type ObjectName struct {
	Text string `xml:",chardata"`
}

type Profile struct {
	metadata.MetadataInfo
	XMLName                   xml.Name                    `xml:"Profile"`
	Xmlns                     string                      `xml:"xmlns,attr"`
	AgentAccesses             AgentAccessList             `xml:"agentAccesses"`
	ApplicationVisibilities   ApplicationVisibilityList   `xml:"applicationVisibilities"`
	CategoryGroupVisibilities CategoryGroupVisibilityList `xml:"categoryGroupVisibilities"`
	ClassAccesses             permissionset.ApexClassList `xml:"classAccesses"`
	Custom                    struct {
		Text string `xml:",chardata"`
	} `xml:"custom"`
	CustomMetadataTypeAccesses     permissionset.CustomMetadataTypeList       `xml:"customMetadataTypeAccesses"`
	CustomPermissions              permissionset.CustomPermissionList         `xml:"customPermissions"`
	CustomSettingAccesses          permissionset.CustomSettingList            `xml:"customSettingAccesses"`
	Description                    *string                                    `xml:"description"`
	ExternalDataSourceAccesses     permissionset.ExternalDataSourceAccessList `xml:"externalDataSourceAccesses"`
	FieldPermissions               permissionset.FieldPermissionsList         `xml:"fieldPermissions"`
	FlowAccesses                   permissionset.FlowAccessList               `xml:"flowAccesses"`
	GenComputingSummaryDefAccesses GenComputingSummaryDefAccessList           `xml:"genComputingSummaryDefAccesses"`
	LayoutAssignments              LayoutAssignmentList                       `xml:"layoutAssignments"`
	LoginFlows                     *LoginFlow                                 `xml:"loginFlows"`
	LoginHours                     *LoginHours                                `xml:"loginHours"`
	LoginIPRanges                  LoginIpRangeList                           `xml:"loginIpRanges"`
	ObjectPermissions              permissionset.ObjectPermissionsList        `xml:"objectPermissions"`
	PageAccesses                   permissionset.PageAccessList               `xml:"pageAccesses"`
	ProfileActionOverrides         ProfileActionOverrideList                  `xml:"profileActionOverrides"`
	RecordTypeVisibilities         RecordTypeVisibilityList                   `xml:"recordTypeVisibilities"`
	ServicePresenceStatusAccesses  ServicePresenceStatusAccessList            `xml:"servicePresenceStatusAccesses"`
	TabVisibilities                TabVisibilityList                          `xml:"tabVisibilities"`
	UserLicense                    string                                     `xml:"userLicense"`
	UserPermissions                permissionset.UserPermissionList           `xml:"userPermissions"`
}

func NewBooleanText(val string) BooleanText {
	return BooleanText{
		Text: val,
	}
}

func (c *Profile) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *Profile) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*Profile, error) {
	p := &Profile{}
	return p, metadata.ParseMetadataXml(p, path)
}
