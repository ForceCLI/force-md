package decisionTableDatasetLinks

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "DecisionTableDatasetLink"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// DecisionTableDatasetLink names the payload a decision table is invoked with.
// Its name is the action name the decisionTableAction invocable action takes.
type DecisionTableDatasetLink struct {
	metadata.MetadataInfo
	XMLName           xml.Name     `xml:"DecisionTableDatasetLink"`
	Xmlns             string       `xml:"xmlns,attr"`
	DecisionTableName *TextLiteral `xml:"decisionTableName"`
	IsDefault         *BooleanText `xml:"isDefault"`
	SetupName         *TextLiteral `xml:"setupName"`
	SourceObject      *TextLiteral `xml:"sourceObject"`
}

func (d *DecisionTableDatasetLink) SetMetadata(m metadata.MetadataInfo) {
	d.MetadataInfo = m
}

func (d *DecisionTableDatasetLink) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*DecisionTableDatasetLink, error) {
	d := &DecisionTableDatasetLink{}
	return d, metadata.ParseMetadataXml(d, path)
}
