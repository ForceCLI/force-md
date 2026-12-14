package entitlementProcesses

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "EntitlementProcess"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// EntitlementProcess is a timeline of milestones applied to the records of an
// object, such as cases, that an entitlement covers. Its file name is the
// process's name.
type EntitlementProcess struct {
	metadata.MetadataInfo
	XMLName                   xml.Name                      `xml:"EntitlementProcess"`
	Xmlns                     string                        `xml:"xmlns,attr"`
	SObjectType               *TextLiteral                  `xml:"SObjectType"`
	Active                    *BooleanText                  `xml:"active"`
	BusinessHours             *TextLiteral                  `xml:"businessHours"`
	Description               *TextLiteral                  `xml:"description"`
	EntryStartDateField       *TextLiteral                  `xml:"entryStartDateField"`
	ExitCriteriaBooleanFilter *TextLiteral                  `xml:"exitCriteriaBooleanFilter"`
	ExitCriteriaFilterItems   []FilterItem                  `xml:"exitCriteriaFilterItems"`
	ExitCriteriaFormula       *TextLiteral                  `xml:"exitCriteriaFormula"`
	IsVersionDefault          *BooleanText                  `xml:"isVersionDefault"`
	Milestones                []EntitlementProcessMilestone `xml:"milestones"`
	Name                      *TextLiteral                  `xml:"name"`
	VersionMaster             *TextLiteral                  `xml:"versionMaster"`
	VersionNotes              *TextLiteral                  `xml:"versionNotes"`
	VersionNumber             *IntegerText                  `xml:"versionNumber"`
}

// EntitlementProcessMilestone is one milestone of an entitlement process.
type EntitlementProcessMilestone struct {
	BusinessHours                *TextLiteral                             `xml:"businessHours"`
	CriteriaBooleanFilter        *TextLiteral                             `xml:"criteriaBooleanFilter"`
	IsDisplayedOnLinkedEntity    *BooleanText                             `xml:"isDisplayedOnLinkedEntity"`
	MilestoneCriteriaFilterItems []FilterItem                             `xml:"milestoneCriteriaFilterItems"`
	MilestoneCriteriaFormula     *TextLiteral                             `xml:"milestoneCriteriaFormula"`
	MilestoneName                *TextLiteral                             `xml:"milestoneName"`
	MinutesCustomClass           *TextLiteral                             `xml:"minutesCustomClass"`
	MinutesToComplete            *IntegerText                             `xml:"minutesToComplete"`
	SuccessActions               []WorkflowActionReference                `xml:"successActions"`
	TimeTriggers                 []EntitlementProcessMilestoneTimeTrigger `xml:"timeTriggers"`
	UseCriteriaStartTime         *BooleanText                             `xml:"useCriteriaStartTime"`
}

// EntitlementProcessMilestoneTimeTrigger runs workflow actions at a time
// relative to a milestone's target time.
type EntitlementProcessMilestoneTimeTrigger struct {
	Actions                 []WorkflowActionReference `xml:"actions"`
	TimeLength              *IntegerText              `xml:"timeLength"`
	WorkflowTimeTriggerUnit *TextLiteral              `xml:"workflowTimeTriggerUnit"`
}

// WorkflowActionReference names a workflow action by name and type.
type WorkflowActionReference struct {
	Name TextLiteral `xml:"name"`
	Type TextLiteral `xml:"type"`
}

// FilterItem is one criterion of an exit or milestone criteria filter.
type FilterItem struct {
	Field      TextLiteral  `xml:"field"`
	Operation  TextLiteral  `xml:"operation"`
	Value      *TextLiteral `xml:"value"`
	ValueField *TextLiteral `xml:"valueField"`
}

func (c *EntitlementProcess) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *EntitlementProcess) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*EntitlementProcess, error) {
	p := &EntitlementProcess{}
	return p, metadata.ParseMetadataXml(p, path)
}
