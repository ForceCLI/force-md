package general

// PackageVersion is the version of an installed package that a component
// refers to, the WSDL's PackageVersion.
type PackageVersion struct {
	MajorNumber TextLiteral  `xml:"majorNumber"`
	MinorNumber TextLiteral  `xml:"minorNumber"`
	Namespace   *TextLiteral `xml:"namespace"`
	PackageId   *TextLiteral `xml:"packageId"`
}
