package metadata_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/metadata/approvalProcesses"
	"github.com/ForceCLI/force-md/metadata/callCenters"
	"github.com/ForceCLI/force-md/metadata/customPermissions"
	"github.com/ForceCLI/force-md/metadata/custommetadata"
	"github.com/ForceCLI/force-md/metadata/dashboardFolder"
	dataSources "github.com/ForceCLI/force-md/metadata/dataSources"
	"github.com/ForceCLI/force-md/metadata/documentFolder"
	"github.com/ForceCLI/force-md/metadata/emailFolder"
	externalCredentials "github.com/ForceCLI/force-md/metadata/externalCredentials"
	flexipage "github.com/ForceCLI/force-md/metadata/flexipages"
	"github.com/ForceCLI/force-md/metadata/lightningOutApps"
	notificationtypes "github.com/ForceCLI/force-md/metadata/notificationtypes"
	"github.com/ForceCLI/force-md/metadata/objects/listview"
	"github.com/ForceCLI/force-md/metadata/permissionsetgroup"
	"github.com/ForceCLI/force-md/metadata/platformEventSubscriberConfigs"
	queues "github.com/ForceCLI/force-md/metadata/queues"
	quickAction "github.com/ForceCLI/force-md/metadata/quickActions"
	remoteSiteSettings "github.com/ForceCLI/force-md/metadata/remoteSiteSettings"
	"github.com/ForceCLI/force-md/metadata/reportFolder"
	"github.com/ForceCLI/force-md/metadata/reportType"
	"github.com/ForceCLI/force-md/metadata/skills"
	tabs "github.com/ForceCLI/force-md/metadata/tabs"
	"github.com/ForceCLI/force-md/writer"
)

// Each file holds the elements of the Metadata API WSDL that these types'
// structures did not have, and writing the structure read from it keeps them.
func TestStructuresKeepEveryElementOfTheirFiles(t *testing.T) {
	cases := []struct {
		name     string
		root     string
		body     string
		open     func(string) (metadata.RegisterableMetadata, error)
		elements []string
	}{
		{
			name: "PermissionSetGroup", root: "PermissionSetGroup",
			body:     `<label>Group</label><mutingPermissionSets>Muted</mutingPermissionSets><permissionSets>Granted</permissionSets>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return permissionsetgroup.Open(p) },
			elements: []string{"<mutingPermissionSets>Muted</mutingPermissionSets>"},
		},
		{
			name: "PlatformEventSubscriberConfig", root: "PlatformEventSubscriberConfig",
			body:     `<batchSize>100</batchSize><isProtected>false</isProtected><masterLabel>Config</masterLabel><platformEventConsumer>OrderTrigger</platformEventConsumer>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return platformEventSubscriberConfigs.Open(p) },
			elements: []string{"<isProtected>false</isProtected>"},
		},
		{
			name: "LightningOutApp", root: "LightningOutApp",
			body:     `<isEnabled>true</isEnabled><isProtected>false</isProtected>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return lightningOutApps.Open(p) },
			elements: []string{"<isProtected>false</isProtected>"},
		},
		{
			name: "FlexiPage", root: "FlexiPage",
			body: `<events><sourceName>list</sourceName><sourceProperties><name>recordId</name><value>Id</value></sourceProperties><sourceType>Component</sourceType><targets><mappings><name>id</name><value>recordId</value></mappings><method>show</method><name>detail</name><properties><name>mode</name><value>view</value></properties><type>LwcServices</type></targets></events>` +
				`<flexiPageRegions><appendable>enabled</appendable><name>main</name><prependable>enabled</prependable><replaceable>disabled</replaceable><type>Region</type></flexiPageRegions>` +
				`<masterLabel>Page</masterLabel><quickActionList><quickActionListItems><quickActionName>NewTask</quickActionName></quickActionListItems></quickActionList>` +
				`<template><name>flexipage:defaultAppHomeTemplate</name><properties><name>tabs</name><type>decorator</type><valueList><valueListItems><value>one</value></valueListItems></valueList></properties></template><type>AppPage</type>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return flexipage.Open(p) },
			elements: []string{
				"<value>Id</value>", "<value>recordId</value>", "<method>show</method>", "<value>view</value>", "<sourceType>Component</sourceType>",
				"<appendable>enabled</appendable>", "<prependable>enabled</prependable>", "<replaceable>disabled</replaceable>",
				"<quickActionName>NewTask</quickActionName>", "<type>decorator</type>", "<value>one</value>",
			},
		},
		{
			name: "QuickAction", root: "QuickAction",
			body: `<canvas>Canvas_App</canvas><flexiPage>Action_Page</flexiPage><isProtected>false</isProtected><label>Act</label><modalSize>Large</modalSize><optionsCreateFeedItem>false</optionsCreateFeedItem>` +
				`<quickActionParameters><name>recordId</name><type>Input</type><value>Id</value></quickActionParameters>` +
				`<quickActionSendEmailOptions><defaultEmailTemplateName>Letters/Welcome</defaultEmailTemplateName><ignoreDefaultEmailTemplateSubject>true</ignoreDefaultEmailTemplateSubject></quickActionSendEmailOptions><type>LightningWebComponent</type>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return quickAction.Open(p) },
			elements: []string{"<canvas>Canvas_App</canvas>", "<flexiPage>Action_Page</flexiPage>", "<isProtected>false</isProtected>", "<modalSize>Large</modalSize>",
				"<name>recordId</name>", "<type>Input</type>", "<value>Id</value>",
				"<defaultEmailTemplateName>Letters/Welcome</defaultEmailTemplateName>", "<ignoreDefaultEmailTemplateSubject>true</ignoreDefaultEmailTemplateSubject>"},
		},
		{
			name: "CustomMetadata", root: "CustomMetadata",
			body:     `<description>About the record</description><label>Record</label><protected>false</protected>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return custommetadata.Open(p) },
			elements: []string{"<description>About the record</description>"},
		},
		{
			name: "ReportFolder", root: "ReportFolder",
			body:     `<accessType>Shared</accessType><name>Reports</name><publicFolderAccess>ReadOnly</publicFolderAccess>` + folderSharedTo,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return reportFolder.Open(p) },
			elements: append([]string{"<publicFolderAccess>ReadOnly</publicFolderAccess>"}, folderSharedToElements...),
		},
		{
			name: "DashboardFolder", root: "DashboardFolder",
			body:     `<accessType>Shared</accessType><name>Dashboards</name><publicFolderAccess>ReadWrite</publicFolderAccess>` + folderSharedTo,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return dashboardFolder.Open(p) },
			elements: append([]string{"<accessType>Shared</accessType>", "<publicFolderAccess>ReadWrite</publicFolderAccess>"}, folderSharedToElements...),
		},
		{
			name: "DocumentFolder", root: "DocumentFolder",
			body:     `<accessType>Shared</accessType>` + folderShare + `<name>Documents</name>` + folderSharedTo,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return documentFolder.Open(p) },
			elements: append([]string{"<accessLevel>View</accessLevel>", "<sharedToType>Group</sharedToType>"}, folderSharedToElements...),
		},
		{
			name: "EmailFolder", root: "EmailFolder",
			body:     `<accessType>Shared</accessType>` + folderShare + `<name>Templates</name>` + folderSharedTo,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return emailFolder.Open(p) },
			elements: append([]string{"<accessLevel>View</accessLevel>", "<sharedToType>Group</sharedToType>"}, folderSharedToElements...),
		},
		{
			name: "ListView", root: "ListView",
			body:     `<fullName>Mine</fullName><filterScope>Everything</filterScope><label>Mine</label><sharedTo><allRestrictedEmployeeUsers></allRestrictedEmployeeUsers><roles>Sales</roles><rolesAndSubordinates>Support</rolesAndSubordinates></sharedTo>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return listview.Open(p) },
			elements: []string{"<allRestrictedEmployeeUsers", "<roles>Sales</roles>", "<rolesAndSubordinates>Support</rolesAndSubordinates>"},
		},
		{
			name: "Skill", root: "Skill",
			body:     `<label>Spanish</label><skillType>Language</skillType>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return skills.Open(p) },
			elements: []string{"<skillType>Language</skillType>"},
		},
		{
			name: "CustomTab", root: "CustomTab",
			body:     `<label>Tab</label><motif>Custom1: Heart</motif><scontrol>Control</scontrol>`,
			open:     func(p string) (metadata.RegisterableMetadata, error) { return tabs.Open(p) },
			elements: []string{"<scontrol>Control</scontrol>"},
		},
		{
			name: "Queue", root: "Queue",
			body: `<doesIncludeBosses>true</doesIncludeBosses><doesSendEmailToMembers>false</doesSendEmailToMembers><name>Queue</name><queueMembers><roleAndSubordinatesInternal><roleAndSubordinateInternal>CEO</roleAndSubordinateInternal></roleAndSubordinatesInternal></queueMembers><queueRoutingConfig>Routing</queueRoutingConfig>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return queues.Open(p) },
			elements: []string{
				"<doesIncludeBosses>true</doesIncludeBosses>",
				"<roleAndSubordinateInternal>CEO</roleAndSubordinateInternal>",
				"<queueRoutingConfig>Routing</queueRoutingConfig>",
			},
		},
		{
			name: "CustomPermission", root: "CustomPermission",
			body: `<connectedApp>App</connectedApp><externalClientApplication>Client</externalClientApplication><isLicensed>false</isLicensed><label>Permission</label><requiredPermission><customPermission>Other</customPermission><dependency>true</dependency></requiredPermission>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return customPermissions.Open(p) },
			elements: []string{
				"<connectedApp>App</connectedApp>",
				"<externalClientApplication>Client</externalClientApplication>",
				"<customPermission>Other</customPermission>",
				"<dependency>true</dependency>",
			},
		},
		{
			name: "ExternalCredential", root: "ExternalCredential",
			body: `<authenticationProtocol>Custom</authenticationProtocol><description>About it</description><externalCredentialParameters><authProvider>Provider</authProvider><externalAuthIdentityProvider>Identity</externalAuthIdentityProvider><parameterName>Name</parameterName><parameterType>AuthProvider</parameterType></externalCredentialParameters><label>Credential</label>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return externalCredentials.Open(p) },
			elements: []string{
				"<description>About it</description>",
				"<authProvider>Provider</authProvider>",
				"<externalAuthIdentityProvider>Identity</externalAuthIdentityProvider>",
			},
		},
		{
			name: "CustomNotificationType", root: "CustomNotificationType",
			body: `<actionGroups><actions><actionLabel>Open</actionLabel><actionName>Open_It</actionName><actionTarget>Target</actionTarget><actionType>Link</actionType></actions><groupName>Group</groupName></actionGroups><customNotifTypeName>Type</customNotifTypeName><description>About it</description><desktop>true</desktop><masterLabel>Type</masterLabel><mobile>true</mobile><slack>false</slack>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return notificationtypes.Open(p) },
			elements: []string{
				"<actionLabel>Open</actionLabel>",
				"<actionName>Open_It</actionName>",
				"<actionTarget>Target</actionTarget>",
				"<actionType>Link</actionType>",
				"<groupName>Group</groupName>",
				"<description>About it</description>",
			},
		},
		{
			name: "CallCenter", root: "CallCenter",
			body: `<adapterUrl>https://example.com</adapterUrl><contactCenterChannels><channel>Voice</channel><contactCenter>Center</contactCenter><omniCallbackFallbackQueue>Fallback</omniCallbackFallbackQueue><omniCallbackHandler>Handler</omniCallbackHandler><voiceMailFallbackQueue>Mail</voiceMailFallbackQueue><voiceMailHandler>MailHandler</voiceMailHandler></contactCenterChannels><displayName>Center</displayName><vendorCallCenterStatusMaps><externalStatus>Busy</externalStatus><servicePresenceStatus>Away</servicePresenceStatus></vendorCallCenterStatusMaps><version>1</version>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return callCenters.Open(p) },
			elements: []string{
				"<channel>Voice</channel>",
				"<contactCenter>Center</contactCenter>",
				"<omniCallbackFallbackQueue>Fallback</omniCallbackFallbackQueue>",
				"<omniCallbackHandler>Handler</omniCallbackHandler>",
				"<voiceMailFallbackQueue>Mail</voiceMailFallbackQueue>",
				"<voiceMailHandler>MailHandler</voiceMailHandler>",
				"<externalStatus>Busy</externalStatus>",
				"<servicePresenceStatus>Away</servicePresenceStatus>",
			},
		},
		{
			name: "ExternalDataSource", root: "ExternalDataSource",
			body: `<endpoint>https://example.com</endpoint><externalDataSrcDescriptors><fullName>Source.Descriptor</fullName><customObject>Thing__x</customObject><descriptor>{}</descriptor><descriptorVersion>1</descriptorVersion><developerName>Descriptor</developerName><externalDataSource>Source</externalDataSource><subtype>Sub</subtype><systemVersion>2</systemVersion><type>Kind</type></externalDataSrcDescriptors><isWritable>false</isWritable><label>Source</label><principalType>Anonymous</principalType><protocol>NoAuthentication</protocol><type>OData4</type>`,
			open: func(p string) (metadata.RegisterableMetadata, error) { return dataSources.Open(p) },
			elements: []string{
				"<fullName>Source.Descriptor</fullName>",
				"<customObject>Thing__x</customObject>",
				"<descriptor>{}</descriptor>",
				"<descriptorVersion>1</descriptorVersion>",
				"<developerName>Descriptor</developerName>",
				"<externalDataSource>Source</externalDataSource>",
				"<subtype>Sub</subtype>",
				"<systemVersion>2</systemVersion>",
				"<type>Kind</type>",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Component")
			content := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<` + c.root + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + c.body + `</` + c.root + ">\n"
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			component, err := c.open(path)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			written, err := writer.Marshal(component)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			for _, element := range c.elements {
				if !strings.Contains(string(written), element) {
					t.Errorf("written file has no %s:\n%s", element, written)
				}
			}
		})
	}
}

// folderShare is a share of a document or email folder, and folderSharedTo
// the sharedTo element of a folder with one of each kind of recipient the
// WSDL's SharedTo type has. folderSharedToElements are the recipients as a
// written file holds them.
const (
	folderShare    = `<folderShares><accessLevel>View</accessLevel><sharedTo>Everyone</sharedTo><sharedToType>Group</sharedToType></folderShares>`
	folderSharedTo = `<sharedTo><allCustomerPortalUsers></allCustomerPortalUsers><allInternalUsers></allInternalUsers><allPartnerUsers></allPartnerUsers><allRestrictedEmployeeUsers></allRestrictedEmployeeUsers><channelProgramGroup>Cpg</channelProgramGroup><channelProgramGroups>Cpgs</channelProgramGroups><group>Grp</group><groups>Grps</groups><guestUser>Guest</guestUser><managerSubordinates>Mgr</managerSubordinates><managers>Mgrs</managers><portalRole>Pr</portalRole><portalRoleAndSubordinates>Prs</portalRoleAndSubordinates><queue>Q</queue><role>R</role><roleAndSubordinates>Rs</roleAndSubordinates><roleAndSubordinatesInternal>Rsi</roleAndSubordinatesInternal><roles>Roles</roles><rolesAndSubordinates>RolesSubs</rolesAndSubordinates><territories>Ts</territories><territoriesAndSubordinates>Tss</territoriesAndSubordinates><territory>T</territory><territoryAndSubordinates>Tas</territoryAndSubordinates></sharedTo>`
)

var folderSharedToElements = []string{
	"<allCustomerPortalUsers", "<allInternalUsers", "<allPartnerUsers", "<allRestrictedEmployeeUsers",
	"<channelProgramGroup>Cpg</channelProgramGroup>", "<channelProgramGroups>Cpgs</channelProgramGroups>",
	"<group>Grp</group>", "<groups>Grps</groups>", "<guestUser>Guest</guestUser>",
	"<managerSubordinates>Mgr</managerSubordinates>", "<managers>Mgrs</managers>",
	"<portalRole>Pr</portalRole>", "<portalRoleAndSubordinates>Prs</portalRoleAndSubordinates>",
	"<queue>Q</queue>", "<role>R</role>", "<roleAndSubordinates>Rs</roleAndSubordinates>",
	"<roleAndSubordinatesInternal>Rsi</roleAndSubordinatesInternal>", "<roles>Roles</roles>",
	"<rolesAndSubordinates>RolesSubs</rolesAndSubordinates>", "<territories>Ts</territories>",
	"<territoriesAndSubordinates>Tss</territoriesAndSubordinates>", "<territory>T</territory>",
	"<territoryAndSubordinates>Tas</territoryAndSubordinates>",
}

// An element a component may leave out is written only when its file has it.
// These were written empty (<slack/>) for a file without them. An org
// accepts a custom permission or a permission set group without a label, a
// queue without doesSendEmailToMembers, a report type without category or
// deployed, a remote site setting without disableProtocolSecurity, and an
// approval process without the elements of approvalProcessBody's cases. A
// dashboard, document or email folder's accessType and an email folder's
// publicFolderAccess were written empty as well, and an email folder's
// sharedTo held no recipient. A quick action's layout item was written with
// an empty emptySpace and uiBehavior when its file left them out.
// approvalProcessBody is an approval process with the elements an org
// requires and no other, whose step has an approver and nothing else.
const approvalProcessBody = `<approvalStep><assignedApprover><approver><type>adhoc</type></approver></assignedApprover></approvalStep><label>Process</label><nextAutomatedApprover><userHierarchyField>Manager</userHierarchyField></nextAutomatedApprover><recordEditability>AdminOnly</recordEditability>`

// quickActionBody is a quick action whose layout item names a field and
// nothing else.
const quickActionBody = `<optionsCreateFeedItem>false</optionsCreateFeedItem><quickActionLayout><layoutSectionStyle>TwoColumnsLeftToRight</layoutSectionStyle><quickActionLayoutColumns><quickActionLayoutItems><field>Subject</field></quickActionLayoutItems></quickActionLayoutColumns></quickActionLayout><targetObject>Task</targetObject><type>Create</type>`

func TestStructuresLeaveOutTheOptionalElementsAFileLacks(t *testing.T) {
	cases := []struct {
		name    string
		root    string
		body    string
		open    func(string) (metadata.RegisterableMetadata, error)
		element string
	}{
		{
			name: "CustomNotificationType", root: "CustomNotificationType",
			body:    `<customNotifTypeName>Type</customNotifTypeName><desktop>true</desktop><masterLabel>Type</masterLabel><mobile>false</mobile>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return notificationtypes.Open(p) },
			element: "<slack",
		},
		{
			name: "ExternalDataSource", root: "ExternalDataSource",
			body:    `<label>Source</label><principalType>Anonymous</principalType><protocol>NoAuthentication</protocol><type>OData4</type>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return dataSources.Open(p) },
			element: "<isWritable",
		},
		{
			name: "PlatformEventSubscriberConfig", root: "PlatformEventSubscriberConfig",
			body:    `<masterLabel>Config</masterLabel><platformEventConsumer>OrderTrigger</platformEventConsumer>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return platformEventSubscriberConfigs.Open(p) },
			element: "<batchSize",
		},
		{
			name: "FlexiPage template", root: "FlexiPage",
			body:    `<masterLabel>Page</masterLabel><type>AppPage</type>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return flexipage.Open(p) },
			element: "<template",
		},
		{
			name: "FlexiPage template property value", root: "FlexiPage",
			body:    `<masterLabel>Page</masterLabel><template><name>flexipage:defaultAppHomeTemplate</name><properties><name>tabs</name><valueList><valueListItems><value>one</value></valueListItems></valueList></properties></template><type>AppPage</type>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return flexipage.Open(p) },
			element: "<value/>",
		},
		{
			name: "QuickAction emptySpace", root: "QuickAction",
			body:    quickActionBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return quickAction.Open(p) },
			element: "<emptySpace",
		},
		{
			name: "QuickAction uiBehavior", root: "QuickAction",
			body:    quickActionBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return quickAction.Open(p) },
			element: "<uiBehavior",
		},
		{
			name: "CustomPermission isLicensed", root: "CustomPermission",
			body:    `<label>Permission</label>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return customPermissions.Open(p) },
			element: "<isLicensed",
		},
		{
			name: "CustomPermission label", root: "CustomPermission",
			body:    `<description>Permission</description>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return customPermissions.Open(p) },
			element: "<label",
		},
		{
			name: "PermissionSetGroup label", root: "PermissionSetGroup",
			body:    `<permissionSets>Sales</permissionSets>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return permissionsetgroup.Open(p) },
			element: "<label",
		},
		{
			name: "Queue doesSendEmailToMembers", root: "Queue",
			body:    `<name>Support</name><queueSobject><sobjectType>Case</sobjectType></queueSobject>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return queues.Open(p) },
			element: "<doesSendEmailToMembers",
		},
		{
			name: "ReportType category", root: "ReportType",
			body:    `<baseObject>Account</baseObject><deployed>true</deployed><label>Accounts</label><sections><columns><field>Name</field><table>Account</table></columns><masterLabel>Accounts</masterLabel></sections>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return reportType.Open(p) },
			element: "<category",
		},
		{
			name: "ReportType deployed", root: "ReportType",
			body:    `<baseObject>Account</baseObject><category>accounts</category><label>Accounts</label><sections><columns><field>Name</field><table>Account</table></columns><masterLabel>Accounts</masterLabel></sections>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return reportType.Open(p) },
			element: "<deployed",
		},
		{
			name: "ApprovalProcess active", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<active",
		},
		{
			name: "ApprovalProcess allowRecall", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<allowRecall",
		},
		{
			name: "ApprovalProcess description", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<description",
		},
		{
			name: "ApprovalProcess enableMobileDeviceAccess", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<enableMobileDeviceAccess",
		},
		{
			name: "ApprovalProcess showApprovalHistory", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<showApprovalHistory",
		},
		{
			name: "ApprovalProcess allowDelegate", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<allowDelegate",
		},
		{
			name: "ApprovalProcess name", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<name",
		},
		{
			name: "ApprovalProcess useApproverFieldOfRecordOwner", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<useApproverFieldOfRecordOwner",
		},
		{
			name: "ApprovalProcess step label", root: "ApprovalProcess",
			body:    approvalProcessBody,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return approvalProcesses.Open(p) },
			element: "<label/>",
		},
		{
			name: "DashboardFolder accessType", root: "DashboardFolder",
			body:    `<name>Dashboards</name>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return dashboardFolder.Open(p) },
			element: "<accessType",
		},
		{
			name: "DocumentFolder accessType", root: "DocumentFolder",
			body:    `<name>Documents</name>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return documentFolder.Open(p) },
			element: "<accessType",
		},
		{
			name: "EmailFolder accessType", root: "EmailFolder",
			body:    `<name>Templates</name>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return emailFolder.Open(p) },
			element: "<accessType",
		},
		{
			name: "EmailFolder publicFolderAccess", root: "EmailFolder",
			body:    `<name>Templates</name>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return emailFolder.Open(p) },
			element: "<publicFolderAccess",
		},
		{
			name: "EmailFolder sharedTo", root: "EmailFolder",
			body:    `<name>Templates</name>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return emailFolder.Open(p) },
			element: "<sharedTo",
		},
		{
			name: "RemoteSiteSetting disableProtocolSecurity", root: "RemoteSiteSetting",
			body:    `<isActive>true</isActive><url>https://example.com</url>`,
			open:    func(p string) (metadata.RegisterableMetadata, error) { return remoteSiteSettings.Open(p) },
			element: "<disableProtocolSecurity",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Component")
			content := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<` + c.root + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + c.body + `</` + c.root + ">\n"
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			component, err := c.open(path)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			written, err := writer.Marshal(component)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if strings.Contains(string(written), c.element) {
				t.Errorf("written file has %s>, which its file lacks:\n%s", c.element, written)
			}
		})
	}
}
