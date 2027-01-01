package field

import (
	. "github.com/ForceCLI/force-md/general"
)

// Picklist is the picklist element of API versions before 38.0.
type Picklist struct {
	ControllingField   *TextLiteral    `xml:"controllingField"`
	PicklistValues     []PicklistValue `xml:"picklistValues"`
	RestrictedPicklist *BooleanText    `xml:"restrictedPicklist"`
	Sorted             *BooleanText    `xml:"sorted"`
}
