package decisionTables

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "DecisionTable"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// DecisionTable is a decision table of the Business Rules Engine: its source,
// its input and output parameters, and how it picks a result.
type DecisionTable struct {
	metadata.MetadataInfo
	XMLName                         xml.Name                 `xml:"DecisionTable"`
	Xmlns                           string                   `xml:"xmlns,attr"`
	CollectOperator                 *TextLiteral             `xml:"collectOperator"`
	ConditionCriteria               *TextLiteral             `xml:"conditionCriteria"`
	ConditionType                   *TextLiteral             `xml:"conditionType"`
	DataSourceType                  *TextLiteral             `xml:"dataSourceType"`
	DecisionTableFileImportVersions []FileImportVersion      `xml:"decisionTableFileImportVersions"`
	DecisionTableParameters         []DecisionTableParameter `xml:"decisionTableParameters"`
	Description                     *TextLiteral             `xml:"description"`
	DoesConsiderNullValue           *BooleanText             `xml:"doesConsiderNullValue"`
	DtRowLevelOverrideType          *TextLiteral             `xml:"dtRowLevelOverrideType"`
	ExecutionType                   *TextLiteral             `xml:"executionType"`
	FilterResultBy                  *TextLiteral             `xml:"filterResultBy"`
	HasIncrementalSyncFailed        *BooleanText             `xml:"hasIncrementalSyncFailed"`
	IsBestFitEnabled                *BooleanText             `xml:"isBestFitEnabled"`
	IsIncrementalSyncEnabled        *BooleanText             `xml:"isIncrementalSyncEnabled"`
	IsVersioned                     *BooleanText             `xml:"isVersioned"`
	SetupName                       *TextLiteral             `xml:"setupName"`
	SourceObject                    *TextLiteral             `xml:"sourceObject"`
	Status                          *TextLiteral             `xml:"status"`
	TableType                       *TextLiteral             `xml:"type"`
	UploadStatus                    *TextLiteral             `xml:"uploadStatus"`
	UsageType                       *TextLiteral             `xml:"usageType"`
}

// DecisionTableParameter is an input or output of a decision table.
type DecisionTableParameter struct {
	DataType       *TextLiteral `xml:"dataType"`
	FieldName      *TextLiteral `xml:"fieldName"`
	FieldPath      *TextLiteral `xml:"fieldPath"`
	IsGroupByField *BooleanText `xml:"isGroupByField"`
	IsRequired     *BooleanText `xml:"isRequired"`
	Operator       *TextLiteral `xml:"operator"`
	Sequence       *TextLiteral `xml:"sequence"`
	SortType       *TextLiteral `xml:"sortType"`
	Usage          *TextLiteral `xml:"usage"`
}

// FileImportVersion is a version of the rows uploaded to a decision table
// whose source is a CSV file.
type FileImportVersion struct {
	LastSyncDate  *TextLiteral `xml:"lastSyncDate"`
	Rank          *TextLiteral `xml:"rank"`
	RefreshStatus *TextLiteral `xml:"refreshStatus"`
	StartDate     *TextLiteral `xml:"startDate"`
	UploadStatus  *TextLiteral `xml:"uploadStatus"`
	VersionName   *TextLiteral `xml:"versionName"`
	VersionNumber *TextLiteral `xml:"versionNumber"`
	VersionStatus *TextLiteral `xml:"versionStatus"`
}

func (d *DecisionTable) SetMetadata(m metadata.MetadataInfo) {
	d.MetadataInfo = m
}

func (d *DecisionTable) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*DecisionTable, error) {
	d := &DecisionTable{}
	return d, metadata.ParseMetadataXml(d, path)
}
