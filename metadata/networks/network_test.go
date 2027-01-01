package network

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

const sampleNetwork = `<?xml version="1.0" encoding="UTF-8"?>
<Network xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowInternalUserLogin>false</allowInternalUserLogin>
    <networkMemberGroups>
        <permissionSet>Portal_Access</permissionSet>
        <permissionSet>Portal_Reports</permissionSet>
        <profile>Customer Community User</profile>
    </networkMemberGroups>
    <status>Live</status>
    <urlPathPrefix>portal</urlPathPrefix>
</Network>
`

func TestNetworkMemberGroupsKeepPermissionSets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Portal.network")
	if err := os.WriteFile(path, []byte(sampleNetwork), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	n, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if n.NetworkMemberGroups == nil || len(n.NetworkMemberGroups.PermissionSet) != 2 {
		t.Fatalf("NetworkMemberGroups = %+v, want two permission sets", n.NetworkMemberGroups)
	}
	if got := n.NetworkMemberGroups.PermissionSet[1].String(); got != "Portal_Reports" {
		t.Errorf("second permission set = %q, want Portal_Reports", got)
	}
	written, err := internal.Marshal(n)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	const groups = `    <networkMemberGroups>
        <permissionSet>Portal_Access</permissionSet>
        <permissionSet>Portal_Reports</permissionSet>
        <profile>Customer Community User</profile>
    </networkMemberGroups>
`
	if !strings.Contains(string(written), groups) {
		t.Errorf("written network lacks its member groups:\n%s", written)
	}
}

func roundTrip(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Probe.network")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	n, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	written, err := internal.Marshal(n)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}

// A network an org retrieved is written back as the org wrote it, without
// the elements the file leaves out.
func TestNetworkRoundTripKeepsARetrievedNetwork(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<Network xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowInternalUserLogin>false</allowInternalUserLogin>
    <allowMembersToFlag>false</allowMembersToFlag>
    <changePasswordTemplate>unfiled$public/AerAutoResponse</changePasswordTemplate>
    <emailSenderAddress>running-user@aer.invalid</emailSenderAddress>
    <emailSenderName>Aer Nav Probe</emailSenderName>
    <enableGuestChatter>false</enableGuestChatter>
    <enableGuestFileAccess>false</enableGuestFileAccess>
    <enableInvitation>false</enableInvitation>
    <enableKnowledgeable>false</enableKnowledgeable>
    <enableNicknameDisplay>true</enableNicknameDisplay>
    <enablePrivateMessages>false</enablePrivateMessages>
    <enableReputation>false</enableReputation>
    <enableShowAllNetworkSettings>false</enableShowAllNetworkSettings>
    <enableSiteAsContainer>false</enableSiteAsContainer>
    <enableTalkingAboutStats>true</enableTalkingAboutStats>
    <enableTopicAssignmentRules>true</enableTopicAssignmentRules>
    <enableTopicSuggestions>false</enableTopicSuggestions>
    <enableUpDownVote>false</enableUpDownVote>
    <forgotPasswordTemplate>unfiled$public/AerAutoResponse</forgotPasswordTemplate>
    <gatherCustomerSentimentData>false</gatherCustomerSentimentData>
    <selfRegistration>false</selfRegistration>
    <sendWelcomeEmail>false</sendWelcomeEmail>
    <site>Aer_Nav_Probe</site>
    <status>UnderConstruction</status>
    <tabs>
        <defaultTab>home</defaultTab>
        <standardTab>Chatter</standardTab>
    </tabs>
    <urlPathPrefix>aernavprobe</urlPathPrefix>
    <welcomeTemplate>unfiled$public/AerAutoResponse</welcomeTemplate>
</Network>
`)
}

func TestNetworkRoundTripKeepsEveryElement(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<Network xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowInternalUserLogin>true</allowInternalUserLogin>
    <allowMembersToFlag>false</allowMembersToFlag>
    <allowedExtensions>pdf,png</allowedExtensions>
    <branding>
        <loginFooterText>Footer &amp; more</loginFooterText>
        <loginLogo>Logo</loginLogo>
        <pageFooter>Page_Footer</pageFooter>
        <pageHeader>Page_Header</pageHeader>
        <primaryColor>#000001</primaryColor>
        <primaryComplementColor>#000002</primaryComplementColor>
        <quaternaryColor>#000003</quaternaryColor>
        <quaternaryComplementColor>#000004</quaternaryComplementColor>
        <secondaryColor>#000005</secondaryColor>
        <tertiaryColor>#000006</tertiaryColor>
        <tertiaryComplementColor>#000007</tertiaryComplementColor>
        <zeronaryColor>#000008</zeronaryColor>
        <zeronaryComplementColor>#000009</zeronaryComplementColor>
    </branding>
    <caseCommentEmailTemplate>unfiled$public/CaseComment</caseCommentEmailTemplate>
    <changePasswordTemplate>unfiled$public/ChangePassword</changePasswordTemplate>
    <chgEmailVerNewTemplate>unfiled$public/VerifyNew</chgEmailVerNewTemplate>
    <chgEmailVerOldTemplate>unfiled$public/VerifyOld</chgEmailVerOldTemplate>
    <communityRoles>
        <customerUserRole>Customer</customerUserRole>
        <employeeUserRole>Employee</employeeUserRole>
        <partnerUserRole>Partner</partnerUserRole>
    </communityRoles>
    <description>Partners &amp; customers</description>
    <deviceActEmailTemplate>unfiled$public/Device</deviceActEmailTemplate>
    <disablePvtPagesForPwdResetInLWR>false</disablePvtPagesForPwdResetInLWR>
    <disableReputationRecordConversations>true</disableReputationRecordConversations>
    <emailDomainSubstitutionEnabled>false</emailDomainSubstitutionEnabled>
    <emailFooterLogo>Footer_Logo</emailFooterLogo>
    <emailFooterText>Sent by the site</emailFooterText>
    <emailSenderAddress>site@example.com</emailSenderAddress>
    <emailSenderName>Site</emailSenderName>
    <embeddedLoginEnabled>false</embeddedLoginEnabled>
    <enableApexCDNCaching>true</enableApexCDNCaching>
    <enableCustomVFErrorPageOverrides>false</enableCustomVFErrorPageOverrides>
    <enableDirectMessages>true</enableDirectMessages>
    <enableExpFriendlyUrlsAsDefault>true</enableExpFriendlyUrlsAsDefault>
    <enableExperienceBundleBasedSnaOverrideEnabled>false</enableExperienceBundleBasedSnaOverrideEnabled>
    <enableGuestChatter>false</enableGuestChatter>
    <enableGuestFileAccess>false</enableGuestFileAccess>
    <enableGuestMemberVisibility>false</enableGuestMemberVisibility>
    <enableImageOptimizationCDN>true</enableImageOptimizationCDN>
    <enableInvitation>false</enableInvitation>
    <enableKnowledgeable>false</enableKnowledgeable>
    <enableLWRExperienceConnectedApp>false</enableLWRExperienceConnectedApp>
    <enableMemberVisibility>true</enableMemberVisibility>
    <enableNicknameDisplay>true</enableNicknameDisplay>
    <enablePrivateMessages>false</enablePrivateMessages>
    <enableReputation>true</enableReputation>
    <enableShowAllNetworkSettings>false</enableShowAllNetworkSettings>
    <enableSiteAsContainer>true</enableSiteAsContainer>
    <enableTalkingAboutStats>true</enableTalkingAboutStats>
    <enableTopicAssignmentRules>true</enableTopicAssignmentRules>
    <enableTopicSuggestions>false</enableTopicSuggestions>
    <enableUpDownVote>false</enableUpDownVote>
    <feedChannel>Feed</feedChannel>
    <forgotPasswordTemplate>unfiled$public/ForgotPassword</forgotPasswordTemplate>
    <gatherCustomerSentimentData>false</gatherCustomerSentimentData>
    <headlessForgotPasswordTemplate>unfiled$public/HeadlessForgot</headlessForgotPasswordTemplate>
    <headlessRegistrationTemplate>unfiled$public/HeadlessRegistration</headlessRegistrationTemplate>
    <lockoutTemplate>unfiled$public/Lockout</lockoutTemplate>
    <logoutUrl>https://example.com/bye</logoutUrl>
    <maxFileSizeKb>2048</maxFileSizeKb>
    <navigationLinkSet>
        <navigationMenuItem>
            <label>Home</label>
            <position>0</position>
            <publiclyAvailable>true</publiclyAvailable>
            <target>/</target>
            <type>InternalLink</type>
        </navigationMenuItem>
    </navigationLinkSet>
    <networkAuthApiSettings>
        <doesForgotPasswordRequireAuth>false</doesForgotPasswordRequireAuth>
        <doesPasswordLoginRequireAuth>true</doesPasswordLoginRequireAuth>
        <doesPwdlessLoginRequireAuth>false</doesPwdlessLoginRequireAuth>
        <doesRegistrationRequireAuth>true</doesRegistrationRequireAuth>
        <emailTmplsAllowlist>
            <emailTemplate>unfiled$public/Allowed</emailTemplate>
        </emailTmplsAllowlist>
        <headlessDiscoveryExecutionUser>discovery@example.com</headlessDiscoveryExecutionUser>
        <headlessDiscoveryHandler>DiscoveryHandler</headlessDiscoveryHandler>
        <isFirstPartyAppsAllowed>true</isFirstPartyAppsAllowed>
        <isForgotPwdAllowed>true</isForgotPwdAllowed>
        <isForgotPwdEmailTemplateAllowlistingEnabled>false</isForgotPwdEmailTemplateAllowlistingEnabled>
        <isHeadlessUserRegistrationAllowed>true</isHeadlessUserRegistrationAllowed>
        <isPwdlessLoginAllowed>false</isPwdlessLoginAllowed>
        <isRecaptchaRequiredForgotPwd>false</isRecaptchaRequiredForgotPwd>
        <isRecaptchaRequiredPwdlessLogin>false</isRecaptchaRequiredPwdlessLogin>
        <isRecaptchaRequiredRgstr>true</isRecaptchaRequiredRgstr>
        <isUniversalClientRgstrAllowed>false</isUniversalClientRgstrAllowed>
        <isUserDisambiguationAllowedForgotPwd>false</isUserDisambiguationAllowedForgotPwd>
        <isUserDisambiguationAllowedUsernamePwd>false</isUserDisambiguationAllowedUsernamePwd>
        <maxPasswordResetAttempts>3</maxPasswordResetAttempts>
        <recaptchaScoreThreshold>0.5</recaptchaScoreThreshold>
        <recaptchaSecretKey>secret</recaptchaSecretKey>
        <registrationExecutionUser>registration@example.com</registrationExecutionUser>
        <registrationHandler>RegistrationHandler</registrationHandler>
        <registrationUserDefaultProfile>Customer Community User</registrationUserDefaultProfile>
    </networkAuthApiSettings>
    <networkMemberGroups>
        <permissionSet>Portal_Access</permissionSet>
        <profile>Customer Community User</profile>
    </networkMemberGroups>
    <networkPageOverrides>
        <changePasswordPageOverrideSetting>Standard</changePasswordPageOverrideSetting>
        <forgotPasswordPageOverrideSetting>Designer</forgotPasswordPageOverrideSetting>
        <homePageOverrideSetting>Designer</homePageOverrideSetting>
        <loginPageOverrideSetting>Designer</loginPageOverrideSetting>
        <selfRegProfilePageOverrideSetting>Designer</selfRegProfilePageOverrideSetting>
    </networkPageOverrides>
    <newSenderAddress>new@example.com</newSenderAddress>
    <pendingSecondaryEmailAddress>pending@example.com</pendingSecondaryEmailAddress>
    <picassoSite>Probe1</picassoSite>
    <pwdlessRegEmailTemplate>unfiled$public/Passwordless</pwdlessRegEmailTemplate>
    <recommendationAudience>
        <recommendationAudienceDetails>
            <audienceCriteriaType>CustomList</audienceCriteriaType>
            <audienceCriteriaValue>list</audienceCriteriaValue>
            <setupName>Audience</setupName>
        </recommendationAudienceDetails>
    </recommendationAudience>
    <recommendationDefinition>
        <recommendationDefinitionDetails>
            <actionUrl>https://example.com/act</actionUrl>
            <description>Do this</description>
            <linkText>Go</linkText>
            <scheduledRecommendations>
                <scheduledRecommendationDetails>
                    <channel>DefaultChannel</channel>
                    <enabled>true</enabled>
                    <rank>1</rank>
                    <recommendationAudience>Audience</recommendationAudience>
                </scheduledRecommendationDetails>
            </scheduledRecommendations>
            <setupName>Recommendation</setupName>
            <title>Recommended</title>
        </recommendationDefinitionDetails>
    </recommendationDefinition>
    <reputationLevels>
        <level>
            <branding>
                <smallImage>Level_Image</smallImage>
            </branding>
            <label>Newbie</label>
            <lowerThreshold>0.0</lowerThreshold>
        </level>
    </reputationLevels>
    <reputationPointsRules>
        <pointsRule>
            <eventType>FeedItemWriteAPost</eventType>
            <points>1</points>
        </pointsRule>
    </reputationPointsRules>
    <secondaryEmailSenderEnabled>false</secondaryEmailSenderEnabled>
    <selfRegMicroBatchSubErrorEmailTemplate>unfiled$public/BatchError</selfRegMicroBatchSubErrorEmailTemplate>
    <selfRegProfile>Customer Community User</selfRegProfile>
    <selfRegistration>false</selfRegistration>
    <sendWelcomeEmail>true</sendWelcomeEmail>
    <site>Probe</site>
    <siteArchiveStatus>NotArchived</siteArchiveStatus>
    <status>Live</status>
    <tabs>
        <customTab>Probe__c</customTab>
        <defaultTab>home</defaultTab>
        <standardTab>Chatter</standardTab>
    </tabs>
    <urlPathPrefix>probe</urlPathPrefix>
    <verificationTemplate>unfiled$public/Verification</verificationTemplate>
    <welcomeTemplate>unfiled$public/Welcome</welcomeTemplate>
</Network>
`)
}

// A network an org retrieved at API 39.0, the last version with branding,
// and at 68.0, with empty communityRoles and networkMemberGroups elements
// (scratch org 00DQL00000kttKk2AI, 2027-01-01).
func TestNetworkRoundTripKeepsBrandingAndEmptyElements(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<Network xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowMembersToFlag>false</allowMembersToFlag>
    <branding>
        <loginFooterText>Aer branding footer</loginFooterText>
        <primaryColor>#112233</primaryColor>
        <primaryComplementColor>#FFFFFF</primaryComplementColor>
        <quaternaryColor>#223344</quaternaryColor>
        <quaternaryComplementColor>#000000</quaternaryComplementColor>
        <secondaryColor>#334455</secondaryColor>
        <tertiaryColor>#445566</tertiaryColor>
        <tertiaryComplementColor>#111111</tertiaryComplementColor>
        <zeronaryColor>#556677</zeronaryColor>
        <zeronaryComplementColor>#222222</zeronaryComplementColor>
    </branding>
    <changePasswordTemplate>unfiled$public/AerBrandingProbeEmail</changePasswordTemplate>
    <description>Aer branding probe</description>
    <emailSenderAddress>running-user@aer.invalid</emailSenderAddress>
    <emailSenderName>Aer Branding Probe</emailSenderName>
    <enableGuestChatter>false</enableGuestChatter>
    <enableInvitation>false</enableInvitation>
    <enableKnowledgeable>false</enableKnowledgeable>
    <enableNicknameDisplay>false</enableNicknameDisplay>
    <enablePrivateMessages>false</enablePrivateMessages>
    <enableReputation>false</enableReputation>
    <enableSiteAsContainer>false</enableSiteAsContainer>
    <forgotPasswordTemplate>unfiled$public/AerBrandingProbeEmail</forgotPasswordTemplate>
    <navigationLinkSet>
        <navigationMenuItem>
            <label>Topics</label>
            <position>1</position>
            <publiclyAvailable>true</publiclyAvailable>
            <target>ShowMoreTopics</target>
            <type>NavigationalTopic</type>
        </navigationMenuItem>
    </navigationLinkSet>
    <networkMemberGroups/>
    <picassoSite>Aer_Branding_Probe1</picassoSite>
    <selfRegistration>false</selfRegistration>
    <sendWelcomeEmail>false</sendWelcomeEmail>
    <site>Aer_Branding_Probe</site>
    <status>UnderConstruction</status>
    <tabs>
        <defaultTab>home</defaultTab>
        <standardTab>Chatter</standardTab>
    </tabs>
    <urlPathPrefix>aerbrandingprobe</urlPathPrefix>
    <welcomeTemplate>unfiled$public/AerBrandingProbeEmail</welcomeTemplate>
</Network>
`)
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<Network xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowInternalUserLogin>false</allowInternalUserLogin>
    <allowMembersToFlag>false</allowMembersToFlag>
    <changePasswordTemplate>unfiled$public/AerBrandingProbeEmail</changePasswordTemplate>
    <communityRoles/>
    <description>Aer branding probe</description>
    <disablePvtPagesForPwdResetInLWR>false</disablePvtPagesForPwdResetInLWR>
    <disableReputationRecordConversations>true</disableReputationRecordConversations>
    <emailDomainSubstitutionEnabled>false</emailDomainSubstitutionEnabled>
    <emailSenderAddress>running-user@aer.invalid</emailSenderAddress>
    <emailSenderName>Aer Branding Probe</emailSenderName>
    <embeddedLoginEnabled>false</embeddedLoginEnabled>
    <enableApexCDNCaching>true</enableApexCDNCaching>
    <enableCustomVFErrorPageOverrides>false</enableCustomVFErrorPageOverrides>
    <enableDirectMessages>true</enableDirectMessages>
    <enableExpFriendlyUrlsAsDefault>false</enableExpFriendlyUrlsAsDefault>
    <enableExperienceBundleBasedSnaOverrideEnabled>true</enableExperienceBundleBasedSnaOverrideEnabled>
    <enableGuestChatter>false</enableGuestChatter>
    <enableGuestFileAccess>false</enableGuestFileAccess>
    <enableGuestMemberVisibility>false</enableGuestMemberVisibility>
    <enableImageOptimizationCDN>false</enableImageOptimizationCDN>
    <enableInvitation>false</enableInvitation>
    <enableKnowledgeable>false</enableKnowledgeable>
    <enableLWRExperienceConnectedApp>false</enableLWRExperienceConnectedApp>
    <enableMemberVisibility>false</enableMemberVisibility>
    <enableNicknameDisplay>false</enableNicknameDisplay>
    <enablePrivateMessages>false</enablePrivateMessages>
    <enableReputation>false</enableReputation>
    <enableShowAllNetworkSettings>false</enableShowAllNetworkSettings>
    <enableSiteAsContainer>false</enableSiteAsContainer>
    <enableTalkingAboutStats>true</enableTalkingAboutStats>
    <enableTopicAssignmentRules>true</enableTopicAssignmentRules>
    <enableTopicSuggestions>false</enableTopicSuggestions>
    <enableUpDownVote>false</enableUpDownVote>
    <forgotPasswordTemplate>unfiled$public/AerBrandingProbeEmail</forgotPasswordTemplate>
    <gatherCustomerSentimentData>false</gatherCustomerSentimentData>
    <headlessForgotPasswordTemplate>unfiled$public/CommunityHeadlessForgotPasswordTemplate</headlessForgotPasswordTemplate>
    <headlessRegistrationTemplate>unfiled$public/CommunityHeadlessRegistrationTemplate</headlessRegistrationTemplate>
    <networkMemberGroups/>
    <networkPageOverrides>
        <changePasswordPageOverrideSetting>Standard</changePasswordPageOverrideSetting>
        <forgotPasswordPageOverrideSetting>Standard</forgotPasswordPageOverrideSetting>
        <homePageOverrideSetting>Standard</homePageOverrideSetting>
        <loginPageOverrideSetting>Standard</loginPageOverrideSetting>
        <selfRegProfilePageOverrideSetting>Standard</selfRegProfilePageOverrideSetting>
    </networkPageOverrides>
    <picassoSite>Aer_Branding_Probe1</picassoSite>
    <secondaryEmailSenderEnabled>false</secondaryEmailSenderEnabled>
    <selfRegistration>false</selfRegistration>
    <sendWelcomeEmail>false</sendWelcomeEmail>
    <site>Aer_Branding_Probe</site>
    <siteArchiveStatus>NotArchived</siteArchiveStatus>
    <status>UnderConstruction</status>
    <tabs>
        <defaultTab>home</defaultTab>
        <standardTab>Chatter</standardTab>
    </tabs>
    <urlPathPrefix>aerbrandingprobe</urlPathPrefix>
    <welcomeTemplate>unfiled$public/AerBrandingProbeEmail</welcomeTemplate>
</Network>
`)
}
