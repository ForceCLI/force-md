package sharingrules

import "github.com/ForceCLI/force-md/general"

// AccessLevel represents an access level field
type AccessLevel struct {
	Text string `xml:",chardata"`
}

// AccountSettings represents account-specific sharing settings
type AccountSettings struct {
	CaseAccessLevel        AccessLevel `xml:"caseAccessLevel"`
	ContactAccessLevel     AccessLevel `xml:"contactAccessLevel"`
	OpportunityAccessLevel AccessLevel `xml:"opportunityAccessLevel"`
}

// Description represents a description field
type Description = general.TextLiteral

// Label represents a label field
type Label = general.TextLiteral

// Group represents a group reference
type Group struct {
	Text string `xml:",chardata"`
}

// Role represents a role reference
type Role struct {
	Text string `xml:",chardata"`
}

// RoleAndSubordinates represents a role and subordinates reference
type RoleAndSubordinates struct {
	Text string `xml:",chardata"`
}

// Queue represents a queue reference
type Queue struct {
	Text string `xml:",chardata"`
}

// AllInternalUsers represents all internal users
type AllInternalUsers struct{}

// GuestUser represents a guest user reference
type GuestUser struct {
	Text string `xml:",chardata"`
}

// Principal represents a principal named by its developer name: a group, a
// role, a territory, a manager or a channel program group.
type Principal struct {
	Text string `xml:",chardata"`
}

// SharedTo represents who a rule shares to, or who owns the records an owner
// or territory rule shares. The elements are in the order of their names, as
// Salesforce writes them.
type SharedTo struct {
	AllCustomerPortalUsers      *AllInternalUsers    `xml:"allCustomerPortalUsers"`
	AllInternalUsers            *AllInternalUsers    `xml:"allInternalUsers"`
	AllPartnerUsers             *AllInternalUsers    `xml:"allPartnerUsers"`
	AllRestrictedEmployeeUsers  *AllInternalUsers    `xml:"allRestrictedEmployeeUsers"`
	ChannelProgramGroup         *Principal           `xml:"channelProgramGroup"`
	ChannelProgramGroups        *Principal           `xml:"channelProgramGroups"`
	Group                       *Group               `xml:"group"`
	Groups                      *Principal           `xml:"groups"`
	GuestUser                   *GuestUser           `xml:"guestUser"`
	ManagerSubordinates         *Principal           `xml:"managerSubordinates"`
	Managers                    *Principal           `xml:"managers"`
	PortalRole                  *Role                `xml:"portalRole"`
	PortalRoleAndSubordinates   *RoleAndSubordinates `xml:"portalRoleAndSubordinates"`
	Queue                       *Queue               `xml:"queue"`
	Role                        *Role                `xml:"role"`
	RoleAndSubordinates         *RoleAndSubordinates `xml:"roleAndSubordinates"`
	RoleAndSubordinatesInternal *RoleAndSubordinates `xml:"roleAndSubordinatesInternal"`
	Roles                       *Principal           `xml:"roles"`
	RolesAndSubordinates        *Principal           `xml:"rolesAndSubordinates"`
	Territories                 *Principal           `xml:"territories"`
	TerritoriesAndSubordinates  *Principal           `xml:"territoriesAndSubordinates"`
	Territory                   *Principal           `xml:"territory"`
	TerritoryAndSubordinates    *Principal           `xml:"territoryAndSubordinates"`
}

// SharedFrom represents who owns the records an owner or territory rule
// shares. The Metadata API gives it the type of SharedTo.
type SharedFrom = SharedTo

// BooleanFilter represents a boolean filter expression
type BooleanFilter struct {
	Text string `xml:",chardata"`
}

// Field represents a field reference
type Field struct {
	Text string `xml:",chardata"`
}

// Operation represents an operation
type Operation struct {
	Text string `xml:",chardata"`
}

// Value represents a value
type Value struct {
	Text string `xml:",chardata"`
}

// CriteriaItem represents a single criteria item in a rule
// An item compares its field with a value, or with another field
// (valueField).
type CriteriaItem struct {
	Field      Field     `xml:"field"`
	Operation  Operation `xml:"operation"`
	Value      *Value    `xml:"value"`
	ValueField *Field    `xml:"valueField"`
}
