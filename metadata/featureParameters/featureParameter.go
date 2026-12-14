// Package featureParameters reads the FeatureParameterBoolean,
// FeatureParameterDate and FeatureParameterInteger types: values a managed
// package's License Management Org and its subscriber orgs exchange.
package featureParameters

import (
	"encoding/xml"
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/html/charset"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const (
	BOOLEAN = "FeatureParameterBoolean"
	DATE    = "FeatureParameterDate"
	INTEGER = "FeatureParameterInteger"
)

// Salesforce takes a feature parameter's type from its file suffix and
// accepts files whose root element names another type, such as
// <PackageBooleanValue> in a .featureParameterBoolean file or
// <FeatureParameterBoolean> in a .featureParameterInteger file. Every one of
// these root elements is therefore read as a feature parameter, typed by the
// suffix, and written back with the root element it was read with.
var rootElements = []string{
	BOOLEAN, DATE, INTEGER,
	"PackageBooleanValue", "PackageDateValue", "PackageIntegerValue",
}

var typeBySuffix = map[string]metadata.MetadataType{
	".featureParameterBoolean": BOOLEAN,
	".featureParameterDate":    DATE,
	".featureParameterInteger": INTEGER,
}

func init() {
	for _, root := range rootElements {
		internal.TypeRegistry.Register(root, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
	}
}

type FeatureParameter struct {
	metadata.MetadataInfo
	// XMLName has no fixed element name so that any of the root elements
	// above can be written back unchanged. Open sets it from the file.
	XMLName           xml.Name
	Xmlns             string       `xml:"xmlns,attr"`
	DataflowDirection *TextLiteral `xml:"dataflowDirection"`
	MasterLabel       *TextLiteral `xml:"masterLabel"`
	Value             *TextLiteral `xml:"value"`

	kind metadata.MetadataType
}

func (c *FeatureParameter) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

// Type returns the type the file suffix names.
func (c *FeatureParameter) Type() metadata.MetadataType {
	return c.kind
}

func Open(path string) (*FeatureParameter, error) {
	base := strings.TrimSuffix(path, "-meta.xml")
	var kind metadata.MetadataType
	for suffix, t := range typeBySuffix {
		if strings.HasSuffix(base, suffix) {
			kind = t
		}
	}
	if kind == "" {
		return nil, fmt.Errorf("%s: a feature parameter file must end in .featureParameterBoolean, .featureParameterDate or .featureParameterInteger", path)
	}
	p := &FeatureParameter{kind: kind}
	if err := metadata.ParseMetadataXml(p, path); err != nil {
		return nil, err
	}
	root, err := rootElement(path)
	if err != nil {
		return nil, err
	}
	p.XMLName = xml.Name{Local: root}
	return p, nil
}

// rootElement returns the name of the first element of the file at path. The
// file is decoded with github.com/nbio/xml, which does not fill in an
// encoding/xml Name, so XMLName is set from here.
func rootElement(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	dec.CharsetReader = charset.NewReaderLabel
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("%s: reading root element: %w", path, err)
		}
		if start, ok := tok.(xml.StartElement); ok {
			return start.Name.Local, nil
		}
	}
}
