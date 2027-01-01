package permissionset

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "PermissionSet"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type Description = TextLiteral

type License struct {
	Text string `xml:",chardata"`
}

type ApexClass struct {
	ApexClass string      `xml:"apexClass"`
	Enabled   BooleanText `xml:"enabled"`
}

type ApexClassList []ApexClass

type ObjectPermissions struct {
	AllowCreate      BooleanText  `xml:"allowCreate"`
	AllowDelete      BooleanText  `xml:"allowDelete"`
	AllowEdit        BooleanText  `xml:"allowEdit"`
	AllowRead        BooleanText  `xml:"allowRead"`
	ModifyAllRecords BooleanText  `xml:"modifyAllRecords"`
	Object           string       `xml:"object"`
	ViewAllFields    *BooleanText `xml:"viewAllFields"`
	ViewAllRecords   BooleanText  `xml:"viewAllRecords"`
}

type ObjectPermissionsList []ObjectPermissions

type FieldPermissions struct {
	Editable BooleanText `xml:"editable"`
	Field    string      `xml:"field"`
	Readable BooleanText `xml:"readable"`
}

func (fp FieldPermissions) GetName() string {
	return fp.Field
}

type FieldPermissionsList []FieldPermissions

type TabSettings struct {
	Tab        string `xml:"tab"`
	Visibility string `xml:"visibility"`
}

type TabSettingsList []TabSettings

type UserPermission struct {
	Enabled BooleanText `xml:"enabled"`
	Name    string      `xml:"name"`
}

type UserPermissionList []UserPermission

type CustomPermission struct {
	Enabled BooleanText `xml:"enabled"`
	Name    string      `xml:"name"`
}

type CustomPermissionList []CustomPermission

type CustomMetadataType struct {
	Enabled BooleanText `xml:"enabled"`
	Name    string      `xml:"name"`
}

type CustomMetadataTypeList []CustomMetadataType

type CustomSetting struct {
	Enabled BooleanText `xml:"enabled"`
	Name    string      `xml:"name"`
}

type CustomSettingList []CustomSetting

type PageAccess struct {
	ApexPage string      `xml:"apexPage"`
	Enabled  BooleanText `xml:"enabled"`
}

type PageAccessList []PageAccess

type ApplicationVisibility struct {
	Application string      `xml:"application"`
	Visible     BooleanText `xml:"visible"`
}

func (av ApplicationVisibility) GetName() string {
	return av.Application
}

type ApplicationVisibilityList []ApplicationVisibility

type ExternalCredentialPrincipalAccess struct {
	Enabled                     BooleanText `xml:"enabled"`
	ExternalCredentialPrincipal string      `xml:"externalCredentialPrincipal"`
}

type ExternalCredentialPrincipalAccessList []ExternalCredentialPrincipalAccess

type ExternalDataSourceAccess struct {
	Enabled            BooleanText `xml:"enabled"`
	ExternalDataSource string      `xml:"externalDataSource"`
}

type ExternalDataSourceAccessList []ExternalDataSourceAccess

type FlowAccess struct {
	Enabled BooleanText `xml:"enabled"`
	Flow    string      `xml:"flow"`
}

type FlowAccessList []FlowAccess

type RecordTypeVisibility struct {
	RecordType string      `xml:"recordType"`
	Visible    BooleanText `xml:"visible"`
}

type RecordTypeVisibilityList []RecordTypeVisibility

type AgentAccess struct {
	AgentName string      `xml:"agentName"`
	Enabled   BooleanText `xml:"enabled"`
}

type AgentAccessList []AgentAccess

type EmailRoutingAddressAccess struct {
	Enabled BooleanText `xml:"enabled"`
	Name    string      `xml:"name"`
}

type EmailRoutingAddressAccessList []EmailRoutingAddressAccess

type GenComputingSummaryDefAccess struct {
	ConfigName string      `xml:"configName"`
	Enabled    BooleanText `xml:"enabled"`
}

type GenComputingSummaryDefAccessList []GenComputingSummaryDefAccess

type ServicePresenceStatusAccess struct {
	Enabled               BooleanText `xml:"enabled"`
	ServicePresenceStatus string      `xml:"servicePresenceStatus"`
}

type ServicePresenceStatusAccessList []ServicePresenceStatusAccess

// DataspaceScopeAccess is a permission set's access to a Data Cloud data
// space. The WSDL leaves the type out; an org reads it.
type DataspaceScopeAccess struct {
	CustomizeActivationDefinitions            *BooleanText `xml:"customizeActivationDefinitions"`
	CustomizeAllDefinitions                   *BooleanText `xml:"customizeAllDefinitions"`
	CustomizeCalculatedInsightDefinitions     *BooleanText `xml:"customizeCalculatedInsightDefinitions"`
	CustomizeDataActionDefinitions            *BooleanText `xml:"customizeDataActionDefinitions"`
	CustomizeDataApplicationDefinitions       *BooleanText `xml:"customizeDataApplicationDefinitions"`
	CustomizeDataObjSecondaryIndexDefinitions *BooleanText `xml:"customizeDataObjSecondaryIndexDefinitions"`
	CustomizeDataShareDefinitions             *BooleanText `xml:"customizeDataShareDefinitions"`
	CustomizeFTestDataspaceScopedDefinition   *BooleanText `xml:"customizeFTestDataspaceScopedDefinition"`
	CustomizeIdentityResolutionDefinitions    *BooleanText `xml:"customizeIdentityResolutionDefinitions"`
	CustomizeMLPredictionDefinitions          *BooleanText `xml:"customizeMLPredictionDefinitions"`
	CustomizeSegmentationDefinitions          *BooleanText `xml:"customizeSegmentationDefinitions"`
	CustomizeSemanticSearchDefinitions        *BooleanText `xml:"customizeSemanticSearchDefinitions"`
	DataAccessLevel                           *TextLiteral `xml:"dataAccessLevel"`
	DataspaceScope                            string       `xml:"dataspaceScope"`
	ObjectAccessLevel                         *TextLiteral `xml:"objectAccessLevel"`
	ViewActivationDefinitions                 *BooleanText `xml:"viewActivationDefinitions"`
	ViewCalculatedInsightDefinitions          *BooleanText `xml:"viewCalculatedInsightDefinitions"`
	ViewDataActionDefinitions                 *BooleanText `xml:"viewDataActionDefinitions"`
	ViewDataApplicationDefinitions            *BooleanText `xml:"viewDataApplicationDefinitions"`
	ViewDataObjSecondaryIndexDefinitions      *BooleanText `xml:"viewDataObjSecondaryIndexDefinitions"`
	ViewDataShareDefinitions                  *BooleanText `xml:"viewDataShareDefinitions"`
	ViewFTestDataspaceScopedDefinition        *BooleanText `xml:"viewFTestDataspaceScopedDefinition"`
	ViewIdentityResolutionDefinitions         *BooleanText `xml:"viewIdentityResolutionDefinitions"`
	ViewMLPredictionDefinitions               *BooleanText `xml:"viewMLPredictionDefinitions"`
	ViewSegmentationDefinitions               *BooleanText `xml:"viewSegmentationDefinitions"`
	ViewSemanticSearchDefinitions             *BooleanText `xml:"viewSemanticSearchDefinitions"`
}

type DataspaceScopeAccessList []DataspaceScopeAccess

// PermissionSet holds the elements of the WSDL's PermissionSet in its order,
// with two an org reads that the WSDL leaves out: dataspaceScopes, and
// userLicense, which API versions 36.0 and earlier have.
type PermissionSet struct {
	metadata.MetadataInfo
	XMLName                             xml.Name                              `xml:"PermissionSet"`
	Xmlns                               string                                `xml:"xmlns,attr"`
	AgentAccesses                       AgentAccessList                       `xml:"agentAccesses"`
	ApplicationVisibilities             ApplicationVisibilityList             `xml:"applicationVisibilities"`
	ClassAccesses                       ApexClassList                         `xml:"classAccesses"`
	CustomMetadataTypeAccesses          CustomMetadataTypeList                `xml:"customMetadataTypeAccesses"`
	CustomPermissions                   CustomPermissionList                  `xml:"customPermissions"`
	CustomSettingAccesses               CustomSettingList                     `xml:"customSettingAccesses"`
	DataspaceScopes                     DataspaceScopeAccessList              `xml:"dataspaceScopes"`
	Description                         *Description                          `xml:"description"`
	EmailRoutingAddressAccesses         EmailRoutingAddressAccessList         `xml:"emailRoutingAddressAccesses"`
	ExternalCredentialPrincipalAccesses ExternalCredentialPrincipalAccessList `xml:"externalCredentialPrincipalAccesses"`
	ExternalDataSourceAccesses          ExternalDataSourceAccessList          `xml:"externalDataSourceAccesses"`
	FieldPermissions                    FieldPermissionsList                  `xml:"fieldPermissions"`
	FlowAccesses                        FlowAccessList                        `xml:"flowAccesses"`
	GenComputingSummaryDefAccesses      GenComputingSummaryDefAccessList      `xml:"genComputingSummaryDefAccesses"`
	HasActivationRequired               BooleanText                           `xml:"hasActivationRequired"`
	Label                               string                                `xml:"label"`
	License                             *License                              `xml:"license"`
	ObjectPermissions                   ObjectPermissionsList                 `xml:"objectPermissions"`
	PageAccesses                        PageAccessList                        `xml:"pageAccesses"`
	RecordTypeVisibilities              RecordTypeVisibilityList              `xml:"recordTypeVisibilities"`
	ServicePresenceStatusAccesses       ServicePresenceStatusAccessList       `xml:"servicePresenceStatusAccesses"`
	TabSettings                         TabSettingsList                       `xml:"tabSettings"`
	UserLicense                         *TextLiteral                          `xml:"userLicense"`
	UserPermissions                     UserPermissionList                    `xml:"userPermissions"`
}

func (c *PermissionSet) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *PermissionSet) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*PermissionSet, error) {
	p := &PermissionSet{}
	return p, metadata.ParseMetadataXml(p, path)
}
