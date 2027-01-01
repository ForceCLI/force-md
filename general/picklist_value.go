package general

// PicklistValue is the WSDL's PicklistValue, with its elements in the WSDL's
// order: a value that a record type or a business process makes available,
// and a value of a picklist field in API versions before 38.0.
type PicklistValue struct {
	FullName               string        `xml:"fullName"`
	Color                  *TextLiteral  `xml:"color"`
	Default                *BooleanText  `xml:"default"`
	Description            *TextLiteral  `xml:"description"`
	IsActive               *BooleanText  `xml:"isActive"`
	AllowEmail             *BooleanText  `xml:"allowEmail"`
	Closed                 *BooleanText  `xml:"closed"`
	ControllingFieldValues []TextLiteral `xml:"controllingFieldValues"`
	Converted              *BooleanText  `xml:"converted"`
	CssExposed             *BooleanText  `xml:"cssExposed"`
	ForecastCategory       *TextLiteral  `xml:"forecastCategory"`
	HighPriority           *BooleanText  `xml:"highPriority"`
	Probability            *IntegerText  `xml:"probability"`
	ReverseRole            *TextLiteral  `xml:"reverseRole"`
	Reviewed               *BooleanText  `xml:"reviewed"`
	Won                    *BooleanText  `xml:"won"`
}
