package layout

import (
	"encoding/xml"
	"fmt"

	. "github.com/ForceCLI/force-md/general"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "Layout"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// Layout holds the elements of the WSDL's Layout in its order.
type Layout struct {
	metadata.MetadataInfo
	XMLName       xml.Name `xml:"Layout"`
	Xmlns         string   `xml:"xmlns,attr"`
	CustomButtons []struct {
		Text string `xml:",chardata"`
	} `xml:"customButtons"`
	CustomConsoleComponents *CustomConsoleComponents `xml:"customConsoleComponents"`
	EmailDefault            *struct {
		Text string `xml:",chardata"`
	} `xml:"emailDefault"`
	ExcludeButtons []struct {
		Text string `xml:",chardata"`
	} `xml:"excludeButtons"`
	FeedLayout *struct {
		AutocollapsePublisher *TextLiteral `xml:"autocollapsePublisher"`
		CompactFeed           *TextLiteral `xml:"compactFeed"`
		FeedFilterPosition    *TextLiteral `xml:"feedFilterPosition"`
		FeedFilters           []struct {
			FeedFilterName *TextLiteral `xml:"feedFilterName"`
			FeedFilterType TextLiteral  `xml:"feedFilterType"`
			FeedItemType   *TextLiteral `xml:"feedItemType"`
		} `xml:"feedFilters"`
		FullWidthFeed              *TextLiteral          `xml:"fullWidthFeed"`
		HideSidebar                *TextLiteral          `xml:"hideSidebar"`
		HighlightExternalFeedItems *TextLiteral          `xml:"highlightExternalFeedItems"`
		LeftComponents             []FeedLayoutComponent `xml:"leftComponents"`
		RightComponents            []FeedLayoutComponent `xml:"rightComponents"`
		UseInlineFiltersInConsole  *TextLiteral          `xml:"useInlineFiltersInConsole"`
	} `xml:"feedLayout"`
	Headers        []TextLiteral `xml:"headers"`
	LayoutSections []struct {
		CustomLabel *struct {
			Text string `xml:",chardata"`
		} `xml:"customLabel"`
		DetailHeading *struct {
			Text string `xml:",chardata"`
		} `xml:"detailHeading"`
		EditHeading *struct {
			Text string `xml:",chardata"`
		} `xml:"editHeading"`
		Label *struct {
			Text string `xml:",chardata"`
		} `xml:"label"`
		LayoutColumns []struct {
			LayoutItems []LayoutItem `xml:"layoutItems"`
			Reserved    *TextLiteral `xml:"reserved"`
		} `xml:"layoutColumns"`
		Style struct {
			Text string `xml:",chardata"`
		} `xml:"style"`
	} `xml:"layoutSections"`
	MiniLayout *struct {
		Fields []struct {
			Text string `xml:",chardata"`
		} `xml:"fields"`
		RelatedLists []RelatedListItem `xml:"relatedLists"`
	} `xml:"miniLayout"`
	MultilineLayoutFields []struct {
		Text string `xml:",chardata"`
	} `xml:"multilineLayoutFields"`
	PlatformActionList *struct {
		ActionListContext struct {
			Text string `xml:",chardata"`
		} `xml:"actionListContext"`
		PlatformActionListItems []struct {
			ActionName struct {
				Text string `xml:",chardata"`
			} `xml:"actionName"`
			ActionType struct {
				Text string `xml:",chardata"`
			} `xml:"actionType"`
			SortOrder struct {
				Text string `xml:",chardata"`
			} `xml:"sortOrder"`
			Subtype *TextLiteral `xml:"subtype"`
		} `xml:"platformActionListItems"`
		RelatedSourceEntity *struct {
			Text string `xml:",chardata"`
		} `xml:"relatedSourceEntity"`
	} `xml:"platformActionList"`
	QuickActionList *struct {
		QuickActionListItems []struct {
			QuickActionName struct {
				Text string `xml:",chardata"`
			} `xml:"quickActionName"`
		} `xml:"quickActionListItems"`
	} `xml:"quickActionList"`
	RelatedContent *struct {
		RelatedContentItems []struct {
			LayoutItem LayoutItem `xml:"layoutItem"`
		} `xml:"relatedContentItems"`
	} `xml:"relatedContent"`
	RelatedLists   []RelatedListItem `xml:"relatedLists"`
	RelatedObjects []struct {
		Text string `xml:",chardata"`
	} `xml:"relatedObjects"`
	RunAssignmentRulesDefault *struct {
		Text string `xml:",chardata"`
	} `xml:"runAssignmentRulesDefault"`
	ShowEmailCheckbox *struct {
		Text string `xml:",chardata"`
	} `xml:"showEmailCheckbox"`
	ShowHighlightsPanel *struct {
		Text string `xml:",chardata"`
	} `xml:"showHighlightsPanel"`
	ShowInteractionLogPanel *struct {
		Text string `xml:",chardata"`
	} `xml:"showInteractionLogPanel"`
	ShowKnowledgeComponent *struct {
		Text string `xml:",chardata"`
	} `xml:"showKnowledgeComponent"`
	ShowRunAssignmentRulesCheckbox *struct {
		Text string `xml:",chardata"`
	} `xml:"showRunAssignmentRulesCheckbox"`
	ShowSolutionSection *struct {
		Text string `xml:",chardata"`
	} `xml:"showSolutionSection"`
	ShowSubmitAndAttachButton *struct {
		Text string `xml:",chardata"`
	} `xml:"showSubmitAndAttachButton"`
	SummaryLayout *struct {
		MasterLabel struct {
			Text string `xml:",chardata"`
		} `xml:"masterLabel"`
		SizeX struct {
			Text string `xml:",chardata"`
		} `xml:"sizeX"`
		SizeY *struct {
			Text string `xml:",chardata"`
		} `xml:"sizeY"`
		SizeZ              *TextLiteral `xml:"sizeZ"`
		SummaryLayoutItems []struct {
			CustomLink *TextLiteral `xml:"customLink"`
			Field      *struct {
				Text string `xml:",chardata"`
			} `xml:"field"`
			PosX struct {
				Text string `xml:",chardata"`
			} `xml:"posX"`
			PosY *struct {
				Text string `xml:",chardata"`
			} `xml:"posY"`
			PosZ *TextLiteral `xml:"posZ"`
		} `xml:"summaryLayoutItems"`
		SummaryLayoutStyle struct {
			Text string `xml:",chardata"`
		} `xml:"summaryLayoutStyle"`
	} `xml:"summaryLayout"`
}

// LayoutItem is an item of a layout section's column or of the related
// content.
type LayoutItem struct {
	AnalyticsCloudComponent *AnalyticsCloudComponentLayoutItem `xml:"analyticsCloudComponent"`
	Behavior                *struct {
		Text string `xml:",chardata"`
	} `xml:"behavior"`
	Canvas     *TextLiteral `xml:"canvas"`
	Component  *TextLiteral `xml:"component"`
	CustomLink *struct {
		Text string `xml:",chardata"`
	} `xml:"customLink"`
	EmptySpace *struct {
		Text string `xml:",chardata"`
	} `xml:"emptySpace"`
	Field *struct {
		Text string `xml:",chardata"`
	} `xml:"field"`
	Height *struct {
		Text string `xml:",chardata"`
	} `xml:"height"`
	Page *struct {
		Text string `xml:",chardata"`
	} `xml:"page"`
	ReportChartComponent *ReportChartComponentLayoutItem `xml:"reportChartComponent"`
	Scontrol             *TextLiteral                    `xml:"scontrol"`
	ShowLabel            *struct {
		Text string `xml:",chardata"`
	} `xml:"showLabel"`
	ShowScrollbars *struct {
		Text string `xml:",chardata"`
	} `xml:"showScrollbars"`
	Width *struct {
		Text string `xml:",chardata"`
	} `xml:"width"`
}

type AnalyticsCloudComponentLayoutItem struct {
	AssetType   TextLiteral  `xml:"assetType"`
	DevName     TextLiteral  `xml:"devName"`
	Error       *TextLiteral `xml:"error"`
	Filter      *TextLiteral `xml:"filter"`
	Height      *TextLiteral `xml:"height"`
	HideOnError *TextLiteral `xml:"hideOnError"`
	ShowHeader  *TextLiteral `xml:"showHeader"`
	ShowSharing *TextLiteral `xml:"showSharing"`
	ShowTitle   *TextLiteral `xml:"showTitle"`
	Width       *TextLiteral `xml:"width"`
}

type ReportChartComponentLayoutItem struct {
	CacheData              *TextLiteral `xml:"cacheData"`
	ContextFilterableField *TextLiteral `xml:"contextFilterableField"`
	Error                  *TextLiteral `xml:"error"`
	HideOnError            *TextLiteral `xml:"hideOnError"`
	IncludeContext         *TextLiteral `xml:"includeContext"`
	ReportName             TextLiteral  `xml:"reportName"`
	ShowTitle              *TextLiteral `xml:"showTitle"`
	Size                   *TextLiteral `xml:"size"`
}

// RelatedListItem is a related list of a layout or of its mini layout.
type RelatedListItem struct {
	CustomButtons []struct {
		Text string `xml:",chardata"`
	} `xml:"customButtons"`
	ExcludeButtons []struct {
		Text string `xml:",chardata"`
	} `xml:"excludeButtons"`
	Fields []struct {
		Text string `xml:",chardata"`
	} `xml:"fields"`
	QuickActions []TextLiteral `xml:"quickActions"`
	RelatedList  struct {
		Text string `xml:",chardata"`
	} `xml:"relatedList"`
	SortField *struct {
		Text string `xml:",chardata"`
	} `xml:"sortField"`
	SortOrder *struct {
		Text string `xml:",chardata"`
	} `xml:"sortOrder"`
}

type FeedLayoutComponent struct {
	ComponentType TextLiteral  `xml:"componentType"`
	Height        *TextLiteral `xml:"height"`
	Page          *TextLiteral `xml:"page"`
}

type CustomConsoleComponents struct {
	PrimaryTabComponents *ConsoleComponents `xml:"primaryTabComponents"`
	SubtabComponents     *ConsoleComponents `xml:"subtabComponents"`
}

// ConsoleComponents holds the WSDL's PrimaryTabComponents and
// SubtabComponents, which have the same elements.
type ConsoleComponents struct {
	Containers []Container `xml:"containers"`
}

type Container struct {
	Height                     *TextLiteral       `xml:"height"`
	IsContainerAutoSizeEnabled TextLiteral        `xml:"isContainerAutoSizeEnabled"`
	Region                     TextLiteral        `xml:"region"`
	SidebarComponents          []SidebarComponent `xml:"sidebarComponents"`
	Style                      TextLiteral        `xml:"style"`
	Unit                       TextLiteral        `xml:"unit"`
	Width                      *TextLiteral       `xml:"width"`
}

type SidebarComponent struct {
	ComponentType TextLiteral          `xml:"componentType"`
	CreateAction  *TextLiteral         `xml:"createAction"`
	EnableLinking *TextLiteral         `xml:"enableLinking"`
	Height        *TextLiteral         `xml:"height"`
	Label         *TextLiteral         `xml:"label"`
	Lookup        *TextLiteral         `xml:"lookup"`
	Page          *TextLiteral         `xml:"page"`
	RelatedLists  []SidebarRelatedList `xml:"relatedLists"`
	Unit          *TextLiteral         `xml:"unit"`
	UpdateAction  *TextLiteral         `xml:"updateAction"`
	Width         *TextLiteral         `xml:"width"`
}

// SidebarRelatedList is the WSDL's RelatedList, a related list of a console
// sidebar component.
type SidebarRelatedList struct {
	HideOnDetail TextLiteral `xml:"hideOnDetail"`
	Name         TextLiteral `xml:"name"`
}

func (c *Layout) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *Layout) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*Layout, error) {
	p := &Layout{}
	return p, metadata.ParseMetadataXml(p, path)
}

func (l *Layout) DeleteField(fieldName string) error {
	fieldDeleted := false

	// Iterate through layout sections
	for sectionIdx := range l.LayoutSections {
		section := &l.LayoutSections[sectionIdx]

		// Iterate through layout columns in each section
		for columnIdx := range section.LayoutColumns {
			column := &section.LayoutColumns[columnIdx]

			// Filter out the field from layout items
			filteredItems := column.LayoutItems[:0]
			for _, item := range column.LayoutItems {
				if item.Field != nil && item.Field.Text == fieldName {
					fieldDeleted = true
					// Skip this item (don't add to filteredItems)
					continue
				}
				filteredItems = append(filteredItems, item)
			}

			column.LayoutItems = filteredItems
		}
	}

	// Also check and remove from multilineLayoutFields
	if l.MultilineLayoutFields != nil {
		filteredMultiline := l.MultilineLayoutFields[:0]
		for _, field := range l.MultilineLayoutFields {
			if field.Text == fieldName {
				fieldDeleted = true
				continue
			}
			filteredMultiline = append(filteredMultiline, field)
		}
		l.MultilineLayoutFields = filteredMultiline
	}

	// Also check and remove from miniLayout fields
	if l.MiniLayout != nil && l.MiniLayout.Fields != nil {
		filteredMini := l.MiniLayout.Fields[:0]
		for _, field := range l.MiniLayout.Fields {
			if field.Text == fieldName {
				fieldDeleted = true
				continue
			}
			filteredMini = append(filteredMini, field)
		}
		l.MiniLayout.Fields = filteredMini
	}

	// Also check and remove from relatedLists fields
	for i := range l.RelatedLists {
		relatedList := &l.RelatedLists[i]
		filteredFields := relatedList.Fields[:0]
		for _, field := range relatedList.Fields {
			if field.Text == fieldName {
				fieldDeleted = true
				continue
			}
			filteredFields = append(filteredFields, field)
		}
		relatedList.Fields = filteredFields
	}

	// Also check and remove from summaryLayout
	if l.SummaryLayout != nil && l.SummaryLayout.SummaryLayoutItems != nil {
		filteredSummary := l.SummaryLayout.SummaryLayoutItems[:0]
		for _, item := range l.SummaryLayout.SummaryLayoutItems {
			if item.Field != nil && item.Field.Text == fieldName {
				fieldDeleted = true
				continue
			}
			filteredSummary = append(filteredSummary, item)
		}
		l.SummaryLayout.SummaryLayoutItems = filteredSummary
	}

	if !fieldDeleted {
		return fmt.Errorf("field '%s' not found in layout", fieldName)
	}

	return nil
}
