package application

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CustomApplication"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

type ProfileActionOverride struct {
	ActionName        string  `xml:"actionName"`
	Content           *string `xml:"content"`
	FormFactor        string  `xml:"formFactor"`
	PageOrSobjectType string  `xml:"pageOrSobjectType"`
	RecordType        *string `xml:"recordType"`
	Type              string  `xml:"type"`
	Profile           string  `xml:"profile"`
}

type ActionOverride struct {
	ActionName struct {
		Text string `xml:",chardata"`
	} `xml:"actionName"`
	Comment *struct {
		Text string `xml:",chardata"`
	} `xml:"comment"`
	Content struct {
		Text string `xml:",chardata"`
	} `xml:"content"`
	FormFactor struct {
		Text string `xml:",chardata"`
	} `xml:"formFactor"`
	SkipRecordTypeSelect struct {
		Text string `xml:",chardata"`
	} `xml:"skipRecordTypeSelect"`
	Type struct {
		Text string `xml:",chardata"`
	} `xml:"type"`
	PageOrSobjectType struct {
		Text string `xml:",chardata"`
	} `xml:"pageOrSobjectType"`
}

type ProfileActionOverrideList []ProfileActionOverride

// CustomShortcut is a keyboard shortcut of a console app that fires an
// event.
type CustomShortcut struct {
	Action      TextLiteral  `xml:"action"`
	Active      TextLiteral  `xml:"active"`
	KeyCommand  TextLiteral  `xml:"keyCommand"`
	Description *TextLiteral `xml:"description"`
	EventName   TextLiteral  `xml:"eventName"`
}

// DefaultShortcut is a keyboard shortcut of a console app for one of the
// console's own actions.
type DefaultShortcut struct {
	Action     TextLiteral `xml:"action"`
	Active     TextLiteral `xml:"active"`
	KeyCommand TextLiteral `xml:"keyCommand"`
}

// KeyboardShortcuts are the keyboard shortcuts of a console app.
type KeyboardShortcuts struct {
	CustomShortcuts  []CustomShortcut  `xml:"customShortcuts"`
	DefaultShortcuts []DefaultShortcut `xml:"defaultShortcuts"`
}

// ListPlacement places the list views of a console app.
type ListPlacement struct {
	Height   *TextLiteral `xml:"height"`
	Location TextLiteral  `xml:"location"`
	Units    *TextLiteral `xml:"units"`
	Width    *TextLiteral `xml:"width"`
}

// LiveAgentConfig is the chat configuration of a console app.
type LiveAgentConfig struct {
	EnableLiveChat        *TextLiteral  `xml:"enableLiveChat"`
	OpenNewAccountSubtab  *TextLiteral  `xml:"openNewAccountSubtab"`
	OpenNewCaseSubtab     *TextLiteral  `xml:"openNewCaseSubtab"`
	OpenNewContactSubtab  *TextLiteral  `xml:"openNewContactSubtab"`
	OpenNewLeadSubtab     *TextLiteral  `xml:"openNewLeadSubtab"`
	OpenNewVFPageSubtab   *TextLiteral  `xml:"openNewVFPageSubtab"`
	PageNamesToOpen       []TextLiteral `xml:"pageNamesToOpen"`
	ShowKnowledgeArticles *TextLiteral  `xml:"showKnowledgeArticles"`
}

// PushNotification names the fields of an object whose changes a console
// app shows.
type PushNotification struct {
	FieldNames []TextLiteral `xml:"fieldNames"`
	ObjectName TextLiteral   `xml:"objectName"`
}

// WorkspaceMapping is a tab of a console app and the field that opens its
// records as subtabs.
type WorkspaceMapping struct {
	FieldName *string `xml:"fieldName"`
	Tab       *string `xml:"tab"`
}

type ConsoleConfig struct {
	ComponentList *struct {
		Alignment  *TextLiteral  `xml:"alignment"`
		Components []TextLiteral `xml:"components"`
	} `xml:"componentList"`
	DetailPageRefreshMethod *TextLiteral       `xml:"detailPageRefreshMethod"`
	FooterColor             *TextLiteral       `xml:"footerColor"`
	HeaderColor             *TextLiteral       `xml:"headerColor"`
	KeyboardShortcuts       *KeyboardShortcuts `xml:"keyboardShortcuts"`
	ListPlacement           *ListPlacement     `xml:"listPlacement"`
	ListRefreshMethod       *TextLiteral       `xml:"listRefreshMethod"`
	LiveAgentConfig         *LiveAgentConfig   `xml:"liveAgentConfig"`
	PrimaryTabColor         *TextLiteral       `xml:"primaryTabColor"`
	PushNotifications       []PushNotification `xml:"pushNotifications"`
	TabLimitConfig          *struct {
		MaxNumberOfPrimaryTabs *TextLiteral `xml:"maxNumberOfPrimaryTabs"`
		MaxNumberOfSubTabs     *TextLiteral `xml:"maxNumberOfSubTabs"`
	} `xml:"tabLimitConfig"`
	WhitelistedDomains []TextLiteral `xml:"whitelistedDomains"`
}

type Preferences struct {
	EnableCustomizeMyTabs        TextLiteral `xml:"enableCustomizeMyTabs"`
	EnableKeyboardShortcuts      TextLiteral `xml:"enableKeyboardShortcuts"`
	EnableListViewHover          TextLiteral `xml:"enableListViewHover"`
	EnableListViewReskin         TextLiteral `xml:"enableListViewReskin"`
	EnableMultiMonitorComponents TextLiteral `xml:"enableMultiMonitorComponents"`
	EnablePinTabs                TextLiteral `xml:"enablePinTabs"`
	EnableTabHover               TextLiteral `xml:"enableTabHover"`
	EnableTabLimits              TextLiteral `xml:"enableTabLimits"`
	SaveUserSessions             TextLiteral `xml:"saveUserSessions"`
}

type CustomApplication struct {
	metadata.MetadataInfo
	XMLName xml.Name `xml:"CustomApplication"`
	Xmlns   string   `xml:"xmlns,attr"`
	// The elements of a console app of API versions 25.0 to 41.0 are named
	// Legacy* where a later element has their name; an org reads them in a
	// package of one of those versions and holds them as the elements of
	// later versions. Every element is in alphabetical order, the order of
	// the elements of each version.
	ActionOverrides []ActionOverride `xml:"actionOverrides"`
	Brand           *struct {
		FooterColor *TextLiteral `xml:"footerColor"`
		HeaderColor struct {
			Text string `xml:",chardata"`
		} `xml:"headerColor"`
		Logo *struct {
			Text string `xml:",chardata"`
		} `xml:"logo"`
		LogoVersion *struct {
			Text string `xml:",chardata"`
		} `xml:"logoVersion"`
		ShouldOverrideOrgTheme struct {
			Text string `xml:",chardata"`
		} `xml:"shouldOverrideOrgTheme"`
	} `xml:"brand"`
	ConsoleConfig               *ConsoleConfig `xml:"consoleConfig"`
	CustomApplicationComponents *struct {
		Alignment                  *TextLiteral  `xml:"alignment"`
		CustomApplicationComponent []TextLiteral `xml:"customApplicationComponent"`
	} `xml:"customApplicationComponents"`
	DefaultLandingTab *struct {
		Text string `xml:",chardata"`
	} `xml:"defaultLandingTab"`
	Description *struct {
		Text string `xml:",chardata"`
	} `xml:"description"`
	LegacyDetailPageRefreshMethod *TextLiteral `xml:"detailPageRefreshMethod"`
	DomainWhitelist               *struct {
		Domain []TextLiteral `xml:"domain"`
	} `xml:"domainWhitelist"`
	EnableCustomizeMyTabs        *TextLiteral `xml:"enableCustomizeMyTabs"`
	EnableKeyboardShortcuts      *TextLiteral `xml:"enableKeyboardShortcuts"`
	EnableListViewHover          *TextLiteral `xml:"enableListViewHover"`
	EnableListViewReskin         *TextLiteral `xml:"enableListViewReskin"`
	EnableMultiMonitorComponents *TextLiteral `xml:"enableMultiMonitorComponents"`
	EnablePinTabs                *TextLiteral `xml:"enablePinTabs"`
	EnableTabHover               *TextLiteral `xml:"enableTabHover"`
	EnableTabLimits              *TextLiteral `xml:"enableTabLimits"`
	FormFactors                  []struct {
		Text string `xml:",chardata"`
	} `xml:"formFactors"`
	IsNavAutoTempTabsDisabled *struct {
		Text string `xml:",chardata"`
	} `xml:"isNavAutoTempTabsDisabled"`
	IsNavPersonalizationDisabled *struct {
		Text string `xml:",chardata"`
	} `xml:"isNavPersonalizationDisabled"`
	IsNavTabPersistenceDisabled *struct {
		Text string `xml:",chardata"`
	} `xml:"isNavTabPersistenceDisabled"`
	IsOmniPinnedViewEnabled *TextLiteral `xml:"isOmniPinnedViewEnabled"`
	IsServiceCloudConsole   *TextLiteral `xml:"isServiceCloudConsole"`
	LegacyKeyboardShortcuts *struct {
		CustomShortcut  []CustomShortcut  `xml:"customShortcut"`
		DefaultShortcut []DefaultShortcut `xml:"defaultShortcut"`
	} `xml:"keyboardShortcuts"`
	Label *struct {
		Text string `xml:",chardata"`
	} `xml:"label"`
	LegacyListPlacement     *ListPlacement   `xml:"listPlacement"`
	LegacyListRefreshMethod *TextLiteral     `xml:"listRefreshMethod"`
	LegacyLiveAgentConfig   *LiveAgentConfig `xml:"liveAgentConfig"`
	Logo                    *struct {
		Text string `xml:",chardata"`
	} `xml:"logo"`
	NavType *struct {
		Text string `xml:",chardata"`
	} `xml:"navType"`
	Preferences             *Preferences              `xml:"preferences"`
	ProfileActionOverrides  ProfileActionOverrideList `xml:"profileActionOverrides"`
	LegacyPushNotifications *struct {
		PushNotification []PushNotification `xml:"pushNotification"`
	} `xml:"pushNotifications"`
	SaveUserSessions *TextLiteral `xml:"saveUserSessions"`
	SetupExperience  *struct {
		Text string `xml:",chardata"`
	} `xml:"setupExperience"`
	SubscriberTabs []TextLiteral `xml:"subscriberTabs"`
	Tab            []TextLiteral `xml:"tab"`
	Tabs           []TextLiteral `xml:"tabs"`
	TabSetType     *TextLiteral  `xml:"tabSetType"`
	UiBundle       *TextLiteral  `xml:"uiBundle"`
	UiType         *struct {
		Text string `xml:",chardata"`
	} `xml:"uiType"`
	UtilityBar *struct {
		Text string `xml:",chardata"`
	} `xml:"utilityBar"`
	WorkspaceConfig *struct {
		Mappings []WorkspaceMapping `xml:"mappings"`
	} `xml:"workspaceConfig"`
	WorkspaceMappings *struct {
		Mapping []WorkspaceMapping `xml:"mapping"`
	} `xml:"workspaceMappings"`
}

func (c *CustomApplication) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *CustomApplication) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CustomApplication, error) {
	p := &CustomApplication{}
	return p, metadata.ParseMetadataXml(p, path)
}
