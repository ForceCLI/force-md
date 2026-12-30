package application

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// A console application keeps its console configuration, keyboard shortcuts,
// preferences and the Omni-Channel and Service Console flags.
func TestConsoleApplicationRoundTrip(t *testing.T) {
	contents := `<?xml version="1.0" encoding="UTF-8"?>
<CustomApplication xmlns="http://soap.sforce.com/2006/04/metadata">
    <consoleConfig>
        <detailPageRefreshMethod>none</detailPageRefreshMethod>
        <keyboardShortcuts>
            <defaultShortcuts>
                <action>FOCUS_CONSOLE</action>
                <active>true</active>
                <keyCommand>ESC</keyCommand>
            </defaultShortcuts>
            <defaultShortcuts>
                <action>REFRESH_TAB</action>
                <active>false</active>
                <keyCommand>SHIFT+R</keyCommand>
            </defaultShortcuts>
        </keyboardShortcuts>
        <listPlacement>
            <location>full</location>
        </listPlacement>
        <listRefreshMethod>none</listRefreshMethod>
    </consoleConfig>
    <defaultLandingTab>standard-home</defaultLandingTab>
    <isNavAutoTempTabsDisabled>false</isNavAutoTempTabsDisabled>
    <isNavPersonalizationDisabled>false</isNavPersonalizationDisabled>
    <isNavTabPersistenceDisabled>false</isNavTabPersistenceDisabled>
    <isOmniPinnedViewEnabled>false</isOmniPinnedViewEnabled>
    <isServiceCloudConsole>true</isServiceCloudConsole>
    <label>Service Console</label>
    <preferences>
        <enableCustomizeMyTabs>false</enableCustomizeMyTabs>
        <enableKeyboardShortcuts>true</enableKeyboardShortcuts>
        <enableListViewHover>true</enableListViewHover>
        <enableListViewReskin>true</enableListViewReskin>
        <enableMultiMonitorComponents>true</enableMultiMonitorComponents>
        <enablePinTabs>true</enablePinTabs>
        <enableTabHover>false</enableTabHover>
        <enableTabLimits>false</enableTabLimits>
        <saveUserSessions>true</saveUserSessions>
    </preferences>
    <tabs>standard-Case</tabs>
    <uiType>Lightning</uiType>
</CustomApplication>
`
	path := filepath.Join(t.TempDir(), "Service_Console.app")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	a, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(a)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the application:\n%s", out)
	}
}

func roundTrip(t *testing.T, contents string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "App.app")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	a, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	out, err := internal.Marshal(a)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != contents {
		t.Errorf("round trip changed the application:\n%s", out)
	}
}

// An application keeps its brand's footer color, its console's component
// list, chat configuration, push notifications and tab limits, its
// subscriber tabs and its UI bundle.
func TestApplicationRoundTripKeepsEveryElement(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<CustomApplication xmlns="http://soap.sforce.com/2006/04/metadata">
    <brand>
        <footerColor>#000000</footerColor>
        <headerColor>#0070D2</headerColor>
        <shouldOverrideOrgTheme>false</shouldOverrideOrgTheme>
    </brand>
    <consoleConfig>
        <componentList>
            <alignment>left</alignment>
            <components>History</components>
        </componentList>
        <detailPageRefreshMethod>none</detailPageRefreshMethod>
        <keyboardShortcuts>
            <customShortcuts>
                <action>Run</action>
                <active>true</active>
                <keyCommand>SHIFT+Q</keyCommand>
                <description>Runs</description>
                <eventName>app.run</eventName>
            </customShortcuts>
        </keyboardShortcuts>
        <listPlacement>
            <location>full</location>
        </listPlacement>
        <listRefreshMethod>none</listRefreshMethod>
        <liveAgentConfig>
            <enableLiveChat>true</enableLiveChat>
            <pageNamesToOpen>ChatPage</pageNamesToOpen>
        </liveAgentConfig>
        <pushNotifications>
            <fieldNames>Status</fieldNames>
            <objectName>Case</objectName>
        </pushNotifications>
        <tabLimitConfig>
            <maxNumberOfPrimaryTabs>10</maxNumberOfPrimaryTabs>
            <maxNumberOfSubTabs>5</maxNumberOfSubTabs>
        </tabLimitConfig>
        <whitelistedDomains>example.com</whitelistedDomains>
    </consoleConfig>
    <isServiceCloudConsole>true</isServiceCloudConsole>
    <label>App</label>
    <subscriberTabs>standard-Case</subscriberTabs>
    <tabs>standard-Case</tabs>
    <uiBundle>appBundle</uiBundle>
</CustomApplication>
`)
}

// A console application of API version 41.0 or earlier keeps the elements of
// those versions, in their order.
func TestLegacyConsoleApplicationRoundTrip(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<CustomApplication xmlns="http://soap.sforce.com/2006/04/metadata">
    <customApplicationComponents>
        <alignment>left</alignment>
        <customApplicationComponent>History</customApplicationComponent>
    </customApplicationComponents>
    <detailPageRefreshMethod>autoRefresh</detailPageRefreshMethod>
    <domainWhitelist>
        <domain>example.com</domain>
    </domainWhitelist>
    <enableCustomizeMyTabs>false</enableCustomizeMyTabs>
    <enableKeyboardShortcuts>true</enableKeyboardShortcuts>
    <enableListViewHover>false</enableListViewHover>
    <enableListViewReskin>false</enableListViewReskin>
    <enableMultiMonitorComponents>true</enableMultiMonitorComponents>
    <enablePinTabs>true</enablePinTabs>
    <enableTabHover>true</enableTabHover>
    <enableTabLimits>false</enableTabLimits>
    <isServiceCloudConsole>true</isServiceCloudConsole>
    <keyboardShortcuts>
        <customShortcut>
            <action>Run</action>
            <active>true</active>
            <keyCommand>SHIFT+Q</keyCommand>
            <description>Runs</description>
            <eventName>app.run</eventName>
        </customShortcut>
        <defaultShortcut>
            <action>CLOSE_TAB</action>
            <active>false</active>
            <keyCommand>C</keyCommand>
        </defaultShortcut>
    </keyboardShortcuts>
    <label>Legacy Console</label>
    <listPlacement>
        <location>left</location>
        <units>percent</units>
        <width>20</width>
    </listPlacement>
    <listRefreshMethod>refreshList</listRefreshMethod>
    <liveAgentConfig>
        <enableLiveChat>true</enableLiveChat>
    </liveAgentConfig>
    <pushNotifications>
        <pushNotification>
            <fieldNames>Subject</fieldNames>
            <objectName>Case</objectName>
        </pushNotification>
    </pushNotifications>
    <saveUserSessions>true</saveUserSessions>
    <tab>standard-Case</tab>
    <tabSetType>Console</tabSetType>
    <workspaceMappings>
        <mapping>
            <fieldName>AccountId</fieldName>
            <tab>standard-Contact</tab>
        </mapping>
    </workspaceMappings>
</CustomApplication>
`)
}
