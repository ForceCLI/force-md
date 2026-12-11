package decisionMatrixDefinitions

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "DecisionMatrixDefinition"

const VERSION_NAME = "DecisionMatrixDefinitionVersion"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
	internal.TypeRegistry.Register(VERSION_NAME, func(path string) (metadata.RegisterableMetadata, error) { return OpenVersion(path) })
}

// DecisionMatrixDefinition is a decision matrix of the Business Rules Engine.
// Its versions are written inside it or as DecisionMatrixDefinitionVersion
// files of their own.
type DecisionMatrixDefinition struct {
	metadata.MetadataInfo
	XMLName     xml.Name        `xml:"DecisionMatrixDefinition"`
	Xmlns       string          `xml:"xmlns,attr"`
	Label       *TextLiteral    `xml:"label"`
	ProcessType *TextLiteral    `xml:"processType"`
	MatrixType  *TextLiteral    `xml:"type"`
	Versions    []MatrixVersion `xml:"versions"`
}

// MatrixVersion is one version of a decision matrix and its columns.
type MatrixVersion struct {
	FullName                 *TextLiteral   `xml:"fullName"`
	Columns                  []MatrixColumn `xml:"columns"`
	DecisionMatrixDefinition *TextLiteral   `xml:"decisionMatrixDefinition"`
	Label                    *TextLiteral   `xml:"label"`
	Rank                     *TextLiteral   `xml:"rank"`
	StartDate                *TextLiteral   `xml:"startDate"`
	Status                   *TextLiteral   `xml:"status"`
	VersionNumber            *TextLiteral   `xml:"versionNumber"`
}

// MatrixColumn is an input or output column of a decision matrix version.
type MatrixColumn struct {
	ColumnType       *TextLiteral `xml:"columnType"`
	DataType         *TextLiteral `xml:"dataType"`
	DisplaySequence  *TextLiteral `xml:"displaySequence"`
	IsWildcardColumn *BooleanText `xml:"isWildcardColumn"`
	Name             *TextLiteral `xml:"name"`
}

func (d *DecisionMatrixDefinition) SetMetadata(m metadata.MetadataInfo) {
	d.MetadataInfo = m
}

func (d *DecisionMatrixDefinition) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*DecisionMatrixDefinition, error) {
	d := &DecisionMatrixDefinition{}
	return d, metadata.ParseMetadataXml(d, path)
}

// DecisionMatrixDefinitionVersion is a version of a decision matrix written
// as a file of its own.
type DecisionMatrixDefinitionVersion struct {
	metadata.MetadataInfo
	XMLName xml.Name `xml:"DecisionMatrixDefinitionVersion"`
	Xmlns   string   `xml:"xmlns,attr"`
	MatrixVersion
}

func (v *DecisionMatrixDefinitionVersion) SetMetadata(m metadata.MetadataInfo) {
	v.MetadataInfo = m
}

func (v *DecisionMatrixDefinitionVersion) Type() metadata.MetadataType {
	return VERSION_NAME
}

func OpenVersion(path string) (*DecisionMatrixDefinitionVersion, error) {
	v := &DecisionMatrixDefinitionVersion{}
	return v, metadata.ParseMetadataXml(v, path)
}
