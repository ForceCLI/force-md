package site_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	site "github.com/ForceCLI/force-md/metadata/sites"
	"github.com/ForceCLI/force-md/repo"
)

func roundTrip(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Probe.site")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	customSite, ok := parsed.(*site.CustomSite)
	if !ok {
		t.Fatalf("read as %T, not *site.CustomSite", parsed)
	}
	written, err := internal.Marshal(customSite)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}

// A site an org retrieved is written back as the org wrote it, without the
// elements the file leaves out.
func TestCustomSiteRoundTripKeepsARetrievedSite(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<CustomSite xmlns="http://soap.sforce.com/2006/04/metadata">
    <active>true</active>
    <allowGuestPaymentsApi>false</allowGuestPaymentsApi>
    <allowHomePage>true</allowHomePage>
    <allowStandardAnswersPages>false</allowStandardAnswersPages>
    <allowStandardIdeasPages>false</allowStandardIdeasPages>
    <allowStandardLookups>true</allowStandardLookups>
    <allowStandardPortalPages>true</allowStandardPortalPages>
    <allowStandardSearch>true</allowStandardSearch>
    <authorizationRequiredPage>TestPage</authorizationRequiredPage>
    <bandwidthExceededPage>TestPage</bandwidthExceededPage>
    <browserXssProtection>true</browserXssProtection>
    <cachePublicVisualforcePagesInProxyServers>true</cachePublicVisualforcePagesInProxyServers>
    <clickjackProtectionLevel>SameOriginOnly</clickjackProtectionLevel>
    <contentSniffingProtection>true</contentSniffingProtection>
    <enableAuraRequests>true</enableAuraRequests>
    <fileNotFoundPage>TestPage</fileNotFoundPage>
    <genericErrorPage>TestPage</genericErrorPage>
    <inMaintenancePage>TestPage</inMaintenancePage>
    <inactiveIndexPage>TestPage</inactiveIndexPage>
    <indexPage>TestPage</indexPage>
    <masterLabel>Aer Nav&apos;s Probe</masterLabel>
    <redirectToCustomDomain>false</redirectToCustomDomain>
    <referrerPolicyOriginWhenCrossOrigin>true</referrerPolicyOriginWhenCrossOrigin>
    <selfRegPage>TestPage</selfRegPage>
    <siteType>ChatterNetwork</siteType>
    <urlPathPrefix>aernavprobe</urlPathPrefix>
</CustomSite>
`)
}

// Reading and writing a site keeps every element of the WSDL's CustomSite
// and each element an org also reads.
func TestCustomSiteRoundTripKeepsEveryElement(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<CustomSite xmlns="http://soap.sforce.com/2006/04/metadata">
    <active>true</active>
    <allowGuestPaymentsApi>false</allowGuestPaymentsApi>
    <allowHomePage>true</allowHomePage>
    <allowStandardAnswersPages>false</allowStandardAnswersPages>
    <allowStandardIdeasPages>false</allowStandardIdeasPages>
    <allowStandardLookups>true</allowStandardLookups>
    <allowStandardPortalPages>true</allowStandardPortalPages>
    <allowStandardSearch>true</allowStandardSearch>
    <analyticsTrackingCode>&lt;script&gt;track(&quot;a&quot;)&lt;/script&gt;</analyticsTrackingCode>
    <authorizationRequiredPage>Unauthorized</authorizationRequiredPage>
    <bandwidthExceededPage>BandwidthExceeded</bandwidthExceededPage>
    <browserXssProtection>true</browserXssProtection>
    <cachePublicVisualforcePagesInProxyServers>true</cachePublicVisualforcePagesInProxyServers>
    <changePasswordPage>ChangePassword</changePasswordPage>
    <chatterAnswersForgotPasswordConfirmPage>AnswersForgotConfirm</chatterAnswersForgotPasswordConfirmPage>
    <chatterAnswersForgotPasswordPage>AnswersForgot</chatterAnswersForgotPasswordPage>
    <chatterAnswersHelpPage>AnswersHelp</chatterAnswersHelpPage>
    <chatterAnswersLoginPage>AnswersLogin</chatterAnswersLoginPage>
    <chatterAnswersRegistrationPage>AnswersRegistration</chatterAnswersRegistrationPage>
    <clickjackProtectionLevel>SameOriginOnly</clickjackProtectionLevel>
    <contentSniffingProtection>true</contentSniffingProtection>
    <cspUpgradeInsecureRequests>true</cspUpgradeInsecureRequests>
    <customWebAddress>www.example.com</customWebAddress>
    <customWebAddresses>
        <certificate>Site_Certificate</certificate>
        <domainName>shop.example.com</domainName>
        <primary>true</primary>
    </customWebAddresses>
    <description>Partners &amp; customers</description>
    <enableAuraRequests>true</enableAuraRequests>
    <favoriteIcon>SiteIcon</favoriteIcon>
    <fileNotFoundPage>FileNotFound</fileNotFoundPage>
    <forgotPasswordPage>ForgotPassword</forgotPasswordPage>
    <genericErrorPage>Exception</genericErrorPage>
    <guestProfile>Probe Profile</guestProfile>
    <inMaintenancePage>InMaintenance</inMaintenancePage>
    <inactiveIndexPage>Inactive</inactiveIndexPage>
    <indexPage>Home</indexPage>
    <masterLabel>Probe</masterLabel>
    <myProfilePage>MyProfile</myProfilePage>
    <portal>Customer Portal</portal>
    <redirectToCustomDomain>false</redirectToCustomDomain>
    <referrerPolicyOriginWhenCrossOrigin>true</referrerPolicyOriginWhenCrossOrigin>
    <requireHttps>true</requireHttps>
    <requireInsecurePortalAccess>false</requireInsecurePortalAccess>
    <robotsTxtPage>Robots</robotsTxtPage>
    <rootComponent>siteforce:sitePage</rootComponent>
    <selfRegPage>SelfRegister</selfRegPage>
    <serverIsDown>Down</serverIsDown>
    <siteAdmin>admin@example.com</siteAdmin>
    <siteGuestRecordDefaultOwner>owner@example.com</siteGuestRecordDefaultOwner>
    <siteIframeWhiteListUrls>
        <url>partner.example.com</url>
    </siteIframeWhiteListUrls>
    <siteRedirectMappings>
        <action>Permanent</action>
        <isActive>true</isActive>
        <isDynamic>false</isDynamic>
        <source>/old</source>
        <target>/new</target>
    </siteRedirectMappings>
    <siteTemplate>SiteTemplate</siteTemplate>
    <siteType>Visualforce</siteType>
    <subdomain>probe</subdomain>
    <urlPathPrefix>probe</urlPathPrefix>
</CustomSite>
`)
}
