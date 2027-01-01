package report

import (
	. "github.com/ForceCLI/force-md/general"
)

// ReportElements holds the elements of the WSDL's Report in its order. A
// report and each block of a joined report hold them. A report's file is
// named by its fullName, which the WSDL also gives a block.
type ReportElements struct {
	FullName                 *TextLiteral                  `xml:"fullName"`
	AggregateFilters         []ReportAggregateFilter       `xml:"aggregateFilters"`
	Aggregates               []ReportAggregate             `xml:"aggregates"`
	Block                    []ReportBlock                 `xml:"block"`
	BlockInfo                *ReportBlockInfo              `xml:"blockInfo"`
	Buckets                  []ReportBucket                `xml:"buckets"`
	Chart                    *ReportChart                  `xml:"chart"`
	ColorRanges              []ReportColorRange            `xml:"colorRanges"`
	Columns                  []ReportColumn                `xml:"columns"`
	CrossFilters             []ReportCrossFilter           `xml:"crossFilters"`
	Currency                 *TextLiteral                  `xml:"currency"`
	CustomDetailFormulas     []ReportCustomDetailFormula   `xml:"customDetailFormulas"`
	DataCategoryFilters      []ReportDataCategoryFilter    `xml:"dataCategoryFilters"`
	Description              *TextLiteral                  `xml:"description"`
	Division                 *TextLiteral                  `xml:"division"`
	Filter                   *ReportFilter                 `xml:"filter"`
	FolderName               *TextLiteral                  `xml:"folderName"`
	Format                   TextLiteral                   `xml:"format"`
	FormattingRules          []ReportFormattingRule        `xml:"formattingRules"`
	GroupingsAcross          []ReportGrouping              `xml:"groupingsAcross"`
	GroupingsDown            []ReportGrouping              `xml:"groupingsDown"`
	HierarchyScopeBindings   []ReportHierarchyScopeBinding `xml:"hierarchyScopeBindings"`
	HistoricalSelector       *ReportHistoricalSelector     `xml:"historicalSelector"`
	IsSmartTotalDisabled     *TextLiteral                  `xml:"isSmartTotalDisabled"`
	Name                     TextLiteral                   `xml:"name"`
	NumSubscriptions         *TextLiteral                  `xml:"numSubscriptions"`
	Params                   []ReportParam                 `xml:"params"`
	ReportType               TextLiteral                   `xml:"reportType"`
	ReportTypeApiName        *TextLiteral                  `xml:"reportTypeApiName"`
	RoleHierarchyFilter      *TextLiteral                  `xml:"roleHierarchyFilter"`
	RowLimit                 *TextLiteral                  `xml:"rowLimit"`
	Scope                    *TextLiteral                  `xml:"scope"`
	ShowCommonRowsOnly       *TextLiteral                  `xml:"showCommonRowsOnly"`
	ShowCurrentDate          *TextLiteral                  `xml:"showCurrentDate"`
	ShowDetails              *TextLiteral                  `xml:"showDetails"`
	ShowGrandTotal           *TextLiteral                  `xml:"showGrandTotal"`
	ShowSubTotals            *TextLiteral                  `xml:"showSubTotals"`
	SortColumn               *TextLiteral                  `xml:"sortColumn"`
	SortOrder                *TextLiteral                  `xml:"sortOrder"`
	TerritoryHierarchyFilter *TextLiteral                  `xml:"territoryHierarchyFilter"`
	TimeFrameFilter          *ReportTimeFrameFilter        `xml:"timeFrameFilter"`
	UserFilter               *TextLiteral                  `xml:"userFilter"`
}

// ReportBlock is one block of a joined report, which holds every element of
// a report.
type ReportBlock = ReportElements

// ReportAggregateFilter filters a report by the value of a summary.
type ReportAggregateFilter struct {
	Aggregate TextLiteral `xml:"aggregate"`
	Operator  TextLiteral `xml:"operator"`
	Value     TextLiteral `xml:"value"`
}

// ReportAggregate is a custom summary formula of a report.
type ReportAggregate struct {
	AcrossGroupingContext *TextLiteral `xml:"acrossGroupingContext"`
	CalculatedFormula     *TextLiteral `xml:"calculatedFormula"`
	Datatype              TextLiteral  `xml:"datatype"`
	Description           *TextLiteral `xml:"description"`
	DeveloperName         TextLiteral  `xml:"developerName"`
	DownGroupingContext   *TextLiteral `xml:"downGroupingContext"`
	IsActive              TextLiteral  `xml:"isActive"`
	IsCrossBlock          *TextLiteral `xml:"isCrossBlock"`
	MasterLabel           TextLiteral  `xml:"masterLabel"`
	ReportType            *TextLiteral `xml:"reportType"`
	Scale                 *TextLiteral `xml:"scale"`
}

// ReportChart is a report's chart.
type ReportChart struct {
	BackgroundColor1            *TextLiteral         `xml:"backgroundColor1"`
	BackgroundColor2            *TextLiteral         `xml:"backgroundColor2"`
	BackgroundFadeDir           *TextLiteral         `xml:"backgroundFadeDir"`
	ChartSummaries              []ReportChartSummary `xml:"chartSummaries"`
	ChartType                   TextLiteral          `xml:"chartType"`
	EnableHoverLabels           *TextLiteral         `xml:"enableHoverLabels"`
	ExpandOthers                *TextLiteral         `xml:"expandOthers"`
	GroupingColumn              *TextLiteral         `xml:"groupingColumn"`
	LegendPosition              *TextLiteral         `xml:"legendPosition"`
	Location                    *TextLiteral         `xml:"location"`
	SecondaryGroupingColumn     *TextLiteral         `xml:"secondaryGroupingColumn"`
	ShowAxisLabels              *TextLiteral         `xml:"showAxisLabels"`
	ShowPercentage              *TextLiteral         `xml:"showPercentage"`
	ShowTotal                   *TextLiteral         `xml:"showTotal"`
	ShowValues                  *TextLiteral         `xml:"showValues"`
	Size                        *TextLiteral         `xml:"size"`
	SummaryAxisManualRangeEnd   *TextLiteral         `xml:"summaryAxisManualRangeEnd"`
	SummaryAxisManualRangeStart *TextLiteral         `xml:"summaryAxisManualRangeStart"`
	SummaryAxisRange            *TextLiteral         `xml:"summaryAxisRange"`
	TextColor                   *TextLiteral         `xml:"textColor"`
	TextSize                    *TextLiteral         `xml:"textSize"`
	Title                       *TextLiteral         `xml:"title"`
	TitleColor                  *TextLiteral         `xml:"titleColor"`
	TitleSize                   *TextLiteral         `xml:"titleSize"`
}

// ReportChartSummary is a value a report's chart shows.
type ReportChartSummary struct {
	Aggregate   *TextLiteral `xml:"aggregate"`
	AxisBinding *TextLiteral `xml:"axisBinding"`
	Column      TextLiteral  `xml:"column"`
}

// ReportColorRange colors a summary by its value.
type ReportColorRange struct {
	Aggregate      *TextLiteral `xml:"aggregate"`
	ColumnName     TextLiteral  `xml:"columnName"`
	HighBreakpoint *TextLiteral `xml:"highBreakpoint"`
	HighColor      TextLiteral  `xml:"highColor"`
	LowBreakpoint  *TextLiteral `xml:"lowBreakpoint"`
	LowColor       TextLiteral  `xml:"lowColor"`
	MidColor       TextLiteral  `xml:"midColor"`
}

// ReportColumn represents a column in a report
type ReportColumn struct {
	AggregateTypes   []TextLiteral `xml:"aggregateTypes"`
	Field            TextLiteral   `xml:"field"`
	IsExtendedColumn *TextLiteral  `xml:"isExtendedColumn"`
	ReverseColors    *TextLiteral  `xml:"reverseColors"`
	ShowChanges      *TextLiteral  `xml:"showChanges"`
}

// ReportCustomDetailFormula is a row-level formula of a report.
type ReportCustomDetailFormula struct {
	CalculatedFormula TextLiteral  `xml:"calculatedFormula"`
	DataType          TextLiteral  `xml:"dataType"`
	Description       *TextLiteral `xml:"description"`
	DeveloperName     TextLiteral  `xml:"developerName"`
	Label             TextLiteral  `xml:"label"`
	Scale             *TextLiteral `xml:"scale"`
}

// ReportDataCategoryFilter filters a report by a data category.
type ReportDataCategoryFilter struct {
	DataCategory      TextLiteral `xml:"dataCategory"`
	DataCategoryGroup TextLiteral `xml:"dataCategoryGroup"`
	Operator          TextLiteral `xml:"operator"`
}

// ReportFormattingRule colors the values of a column.
type ReportFormattingRule struct {
	Aggregate  *TextLiteral                `xml:"aggregate"`
	ColumnName TextLiteral                 `xml:"columnName"`
	Values     []ReportFormattingRuleValue `xml:"values"`
}

// ReportFormattingRuleValue is one range of a formatting rule.
type ReportFormattingRuleValue struct {
	BackgroundColor *TextLiteral `xml:"backgroundColor"`
	RangeUpperBound *TextLiteral `xml:"rangeUpperBound"`
}

// ReportGrouping groups a report's rows (groupingsDown) or columns
// (groupingsAcross).
type ReportGrouping struct {
	AggregateType    *TextLiteral `xml:"aggregateType"`
	DateGranularity  *TextLiteral `xml:"dateGranularity"`
	Field            TextLiteral  `xml:"field"`
	HierarchyApiName *TextLiteral `xml:"hierarchyApiName"`
	SortByName       *TextLiteral `xml:"sortByName"`
	SortOrder        TextLiteral  `xml:"sortOrder"`
	SortType         *TextLiteral `xml:"sortType"`
}

// ReportGroupingAcross represents a grouping across in a report
type ReportGroupingAcross = ReportGrouping

// ReportGroupingDown represents a grouping down in a report
type ReportGroupingDown = ReportGrouping

// ReportHierarchyScopeBinding limits a report to a node of a hierarchy.
type ReportHierarchyScopeBinding struct {
	HierarchyApiName     TextLiteral  `xml:"hierarchyApiName"`
	HierarchyNodeApiName *TextLiteral `xml:"hierarchyNodeApiName"`
	ScopeType            TextLiteral  `xml:"scopeType"`
}

// ReportHistoricalSelector selects the snapshot dates of a historical trend
// report.
type ReportHistoricalSelector struct {
	Snapshot []TextLiteral `xml:"snapshot"`
}

// ReportFilterCriteriaItem represents a filter criteria item in a report
type ReportFilterCriteriaItem struct {
	Column         TextLiteral  `xml:"column"`
	ColumnToColumn *TextLiteral `xml:"columnToColumn"`
	IsUnlocked     *TextLiteral `xml:"isUnlocked"`
	Operator       TextLiteral  `xml:"operator"`
	Snapshot       *TextLiteral `xml:"snapshot"`
	Value          TextLiteral  `xml:"value"`
}

// ReportFilter represents a filter in a report
type ReportFilter struct {
	BooleanFilter *TextLiteral               `xml:"booleanFilter"`
	CriteriaItems []ReportFilterCriteriaItem `xml:"criteriaItems"`
	Language      *TextLiteral               `xml:"language"`
}

// ReportBucketSourceValue is one source of a bucket value: a picklist or text
// value, or a numeric range bounded by from and to
type ReportBucketSourceValue struct {
	From        *TextLiteral `xml:"from"`
	SourceValue *TextLiteral `xml:"sourceValue"`
	To          *TextLiteral `xml:"to"`
}

// ReportBucketValue represents a bucket value
type ReportBucketValue struct {
	SourceValues []ReportBucketSourceValue `xml:"sourceValues"`
	Value        TextLiteral               `xml:"value"`
}

// ReportBucket represents a bucket in a report
type ReportBucket struct {
	BucketType       TextLiteral         `xml:"bucketType"`
	DeveloperName    TextLiteral         `xml:"developerName"`
	MasterLabel      TextLiteral         `xml:"masterLabel"`
	NullTreatment    *TextLiteral        `xml:"nullTreatment"`
	OtherBucketLabel *TextLiteral        `xml:"otherBucketLabel"`
	SourceColumnName TextLiteral         `xml:"sourceColumnName"`
	UseOther         *TextLiteral        `xml:"useOther"`
	Values           []ReportBucketValue `xml:"values"`
}

// ReportParam represents a report parameter
type ReportParam struct {
	Name  TextLiteral `xml:"name"`
	Value TextLiteral `xml:"value"`
}

// ReportTimeFrameFilter represents the date range a report covers
type ReportTimeFrameFilter struct {
	DateColumn TextLiteral  `xml:"dateColumn"`
	EndDate    *TextLiteral `xml:"endDate"`
	Interval   TextLiteral  `xml:"interval"`
	StartDate  *TextLiteral `xml:"startDate"`
}

// ReportCrossFilter represents a cross filter, which filters a report by its
// related records
type ReportCrossFilter struct {
	CriteriaItems          []ReportFilterCriteriaItem `xml:"criteriaItems"`
	Operation              TextLiteral                `xml:"operation"`
	PrimaryTableColumn     TextLiteral                `xml:"primaryTableColumn"`
	RelatedTable           TextLiteral                `xml:"relatedTable"`
	RelatedTableJoinColumn TextLiteral                `xml:"relatedTableJoinColumn"`
}

// ReportBlockInfo identifies a block of a joined report, or, at the top
// level of a joined report, the report itself
type ReportBlockInfo struct {
	AggregateReferences []struct {
		Aggregate TextLiteral `xml:"aggregate"`
	} `xml:"aggregateReferences"`
	BlockId   NillableText `xml:"blockId"`
	JoinTable TextLiteral  `xml:"joinTable"`
}
