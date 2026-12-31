package actionableListDefinitions

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "ActionableListDefinition"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// ActionableListDefinition defines an actionable list: the dataset or object
// its members come from and the columns and member statuses it shows. It is
// stored as actionableListDefinitions/<Name>.actionableListDefinition.
type ActionableListDefinition struct {
	metadata.MetadataInfo
	XMLName                      xml.Name                      `xml:"ActionableListDefinition"`
	Xmlns                        string                        `xml:"xmlns,attr"`
	ActionableListDatasetColumns []ActionableListDatasetColumn `xml:"actionableListDatasetColumns"`
	ActionableListMemberStatuses []ActionableListMemberStatus  `xml:"actionableListMemberStatuses"`
	BatchCalcJobDefinition       *TextLiteral                  `xml:"batchCalcJobDefinition"`
	DatasetName                  *TextLiteral                  `xml:"datasetName"`
	Description                  *TextLiteral                  `xml:"description"`
	EdgeMart                     *TextLiteral                  `xml:"edgeMart"`
	IsActive                     *BooleanText                  `xml:"isActive"`
	IsProtected                  *BooleanText                  `xml:"isProtected"`
	MasterLabel                  *TextLiteral                  `xml:"masterLabel"`
	ObjectName                   *TextLiteral                  `xml:"objectName"`
	SourceObjectFieldName        *TextLiteral                  `xml:"sourceObjectFieldName"`
	SourceObjectName             *TextLiteral                  `xml:"sourceObjectName"`
	SourceType                   *TextLiteral                  `xml:"sourceType"`
	ListType                     *TextLiteral                  `xml:"type"`
}

// ActionableListDatasetColumn is a column of an actionable list.
type ActionableListDatasetColumn struct {
	DataDomain               *TextLiteral `xml:"dataDomain"`
	DataType                 *TextLiteral `xml:"dataType"`
	DisplayOrder             *IntegerText `xml:"displayOrder"`
	IsDefault                *BooleanText `xml:"isDefault"`
	IsGroupedByListDefObj    *BooleanText `xml:"isGroupedByListDefObj"`
	IsSourceObjectField      *BooleanText `xml:"isSourceObjectField"`
	IsTypeAheadSearchEnabled *BooleanText `xml:"isTypeAheadSearchEnabled"`
	ObjectName               *TextLiteral `xml:"objectName"`
	SourceColumnApiName      *TextLiteral `xml:"sourceColumnApiName"`
	SourceFieldName          *TextLiteral `xml:"sourceFieldName"`
}

// ActionableListMemberStatus is a status a member of an actionable list can
// have.
type ActionableListMemberStatus struct {
	IconName *TextLiteral `xml:"iconName"`
	Status   *TextLiteral `xml:"status"`
}

func (s *ActionableListDefinition) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func (s *ActionableListDefinition) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*ActionableListDefinition, error) {
	s := &ActionableListDefinition{}
	return s, metadata.ParseMetadataXml(s, path)
}
