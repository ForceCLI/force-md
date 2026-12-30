// Package share holds the elements of the Metadata API that say who a
// component is shared with, which several types have.
package share

import (
	. "github.com/ForceCLI/force-md/general"
)

// SharedTo lists who a component is shared with: the WSDL's SharedTo type,
// which a list view and a folder have.
type SharedTo struct {
	AllCustomerPortalUsers      *TextLiteral  `xml:"allCustomerPortalUsers"`
	AllInternalUsers            *TextLiteral  `xml:"allInternalUsers"`
	AllPartnerUsers             *TextLiteral  `xml:"allPartnerUsers"`
	AllRestrictedEmployeeUsers  *TextLiteral  `xml:"allRestrictedEmployeeUsers"`
	ChannelProgramGroup         []TextLiteral `xml:"channelProgramGroup"`
	ChannelProgramGroups        []TextLiteral `xml:"channelProgramGroups"`
	Group                       []TextLiteral `xml:"group"`
	Groups                      []TextLiteral `xml:"groups"`
	GuestUser                   []TextLiteral `xml:"guestUser"`
	ManagerSubordinates         []TextLiteral `xml:"managerSubordinates"`
	Managers                    []TextLiteral `xml:"managers"`
	PortalRole                  []TextLiteral `xml:"portalRole"`
	PortalRoleAndSubordinates   []TextLiteral `xml:"portalRoleAndSubordinates"`
	Queue                       []TextLiteral `xml:"queue"`
	Role                        []TextLiteral `xml:"role"`
	RoleAndSubordinates         []TextLiteral `xml:"roleAndSubordinates"`
	RoleAndSubordinatesInternal []TextLiteral `xml:"roleAndSubordinatesInternal"`
	Roles                       []TextLiteral `xml:"roles"`
	RolesAndSubordinates        []TextLiteral `xml:"rolesAndSubordinates"`
	Territories                 []TextLiteral `xml:"territories"`
	TerritoriesAndSubordinates  []TextLiteral `xml:"territoriesAndSubordinates"`
	Territory                   []TextLiteral `xml:"territory"`
	TerritoryAndSubordinates    []TextLiteral `xml:"territoryAndSubordinates"`
}

// FolderShare is one share of a folder: the WSDL's FolderShare type.
type FolderShare struct {
	AccessLevel  TextLiteral `xml:"accessLevel"`
	SharedTo     TextLiteral `xml:"sharedTo"`
	SharedToType TextLiteral `xml:"sharedToType"`
}
