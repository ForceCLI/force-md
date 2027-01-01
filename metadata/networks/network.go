package network

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/metadata/navigationMenus"
)

const NAME = "Network"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// Network is an Experience Cloud site, stored as networks/<Name>.network. Its
// elements are those of the WSDL's Network, in the WSDL's order, and
// branding, in its alphabetical place. An org writes branding at API 40.0
// and earlier.
type Network struct {
	metadata.MetadataInfo
	XMLName                                       xml.Name                    `xml:"Network"`
	Xmlns                                         string                      `xml:"xmlns,attr"`
	AllowInternalUserLogin                        *BooleanText                `xml:"allowInternalUserLogin"`
	AllowMembersToFlag                            *BooleanText                `xml:"allowMembersToFlag"`
	AllowedExtensions                             *TextLiteral                `xml:"allowedExtensions"`
	Branding                                      *Branding                   `xml:"branding"`
	CaseCommentEmailTemplate                      *TextLiteral                `xml:"caseCommentEmailTemplate"`
	ChangePasswordTemplate                        *TextLiteral                `xml:"changePasswordTemplate"`
	ChgEmailVerNewTemplate                        *TextLiteral                `xml:"chgEmailVerNewTemplate"`
	ChgEmailVerOldTemplate                        *TextLiteral                `xml:"chgEmailVerOldTemplate"`
	CommunityRoles                                *CommunityRoles             `xml:"communityRoles"`
	Description                                   *TextLiteral                `xml:"description"`
	DeviceActEmailTemplate                        *TextLiteral                `xml:"deviceActEmailTemplate"`
	DisablePvtPagesForPwdResetInLWR               *BooleanText                `xml:"disablePvtPagesForPwdResetInLWR"`
	DisableReputationRecordConversations          *BooleanText                `xml:"disableReputationRecordConversations"`
	EmailDomainSubstitutionEnabled                *BooleanText                `xml:"emailDomainSubstitutionEnabled"`
	EmailFooterLogo                               *TextLiteral                `xml:"emailFooterLogo"`
	EmailFooterText                               *TextLiteral                `xml:"emailFooterText"`
	EmailSenderAddress                            *TextLiteral                `xml:"emailSenderAddress"`
	EmailSenderName                               *TextLiteral                `xml:"emailSenderName"`
	EmbeddedLoginEnabled                          *BooleanText                `xml:"embeddedLoginEnabled"`
	EnableApexCDNCaching                          *BooleanText                `xml:"enableApexCDNCaching"`
	EnableCustomVFErrorPageOverrides              *BooleanText                `xml:"enableCustomVFErrorPageOverrides"`
	EnableDirectMessages                          *BooleanText                `xml:"enableDirectMessages"`
	EnableExpFriendlyUrlsAsDefault                *BooleanText                `xml:"enableExpFriendlyUrlsAsDefault"`
	EnableExperienceBundleBasedSnaOverrideEnabled *BooleanText                `xml:"enableExperienceBundleBasedSnaOverrideEnabled"`
	EnableGuestChatter                            *BooleanText                `xml:"enableGuestChatter"`
	EnableGuestFileAccess                         *BooleanText                `xml:"enableGuestFileAccess"`
	EnableGuestMemberVisibility                   *BooleanText                `xml:"enableGuestMemberVisibility"`
	EnableImageOptimizationCDN                    *BooleanText                `xml:"enableImageOptimizationCDN"`
	EnableInvitation                              *BooleanText                `xml:"enableInvitation"`
	EnableKnowledgeable                           *BooleanText                `xml:"enableKnowledgeable"`
	EnableLWRExperienceConnectedApp               *BooleanText                `xml:"enableLWRExperienceConnectedApp"`
	EnableMemberVisibility                        *BooleanText                `xml:"enableMemberVisibility"`
	EnableNicknameDisplay                         *BooleanText                `xml:"enableNicknameDisplay"`
	EnablePrivateMessages                         *BooleanText                `xml:"enablePrivateMessages"`
	EnableReputation                              *BooleanText                `xml:"enableReputation"`
	EnableShowAllNetworkSettings                  *BooleanText                `xml:"enableShowAllNetworkSettings"`
	EnableSiteAsContainer                         *BooleanText                `xml:"enableSiteAsContainer"`
	EnableTalkingAboutStats                       *BooleanText                `xml:"enableTalkingAboutStats"`
	EnableTopicAssignmentRules                    *BooleanText                `xml:"enableTopicAssignmentRules"`
	EnableTopicSuggestions                        *BooleanText                `xml:"enableTopicSuggestions"`
	EnableUpDownVote                              *BooleanText                `xml:"enableUpDownVote"`
	FeedChannel                                   *TextLiteral                `xml:"feedChannel"`
	ForgotPasswordTemplate                        *TextLiteral                `xml:"forgotPasswordTemplate"`
	GatherCustomerSentimentData                   *BooleanText                `xml:"gatherCustomerSentimentData"`
	HeadlessForgotPasswordTemplate                *TextLiteral                `xml:"headlessForgotPasswordTemplate"`
	HeadlessRegistrationTemplate                  *TextLiteral                `xml:"headlessRegistrationTemplate"`
	LockoutTemplate                               *TextLiteral                `xml:"lockoutTemplate"`
	LogoutUrl                                     *TextLiteral                `xml:"logoutUrl"`
	MaxFileSizeKb                                 *IntegerText                `xml:"maxFileSizeKb"`
	NavigationLinkSet                             *NavigationLinkSet          `xml:"navigationLinkSet"`
	NetworkAuthApiSettings                        *NetworkAuthApiSettings     `xml:"networkAuthApiSettings"`
	NetworkMemberGroups                           *NetworkMemberGroup         `xml:"networkMemberGroups"`
	NetworkPageOverrides                          *NetworkPageOverride        `xml:"networkPageOverrides"`
	NewSenderAddress                              *TextLiteral                `xml:"newSenderAddress"`
	PendingSecondaryEmailAddress                  *TextLiteral                `xml:"pendingSecondaryEmailAddress"`
	PicassoSite                                   *TextLiteral                `xml:"picassoSite"`
	PwdlessRegEmailTemplate                       *TextLiteral                `xml:"pwdlessRegEmailTemplate"`
	RecommendationAudience                        *RecommendationAudience     `xml:"recommendationAudience"`
	RecommendationDefinition                      *RecommendationDefinition   `xml:"recommendationDefinition"`
	ReputationLevels                              *ReputationLevelDefinitions `xml:"reputationLevels"`
	ReputationPointsRules                         *ReputationPointsRules      `xml:"reputationPointsRules"`
	SecondaryEmailSenderEnabled                   *BooleanText                `xml:"secondaryEmailSenderEnabled"`
	SelfRegMicroBatchSubErrorEmailTemplate        *TextLiteral                `xml:"selfRegMicroBatchSubErrorEmailTemplate"`
	SelfRegProfile                                *TextLiteral                `xml:"selfRegProfile"`
	SelfRegistration                              *BooleanText                `xml:"selfRegistration"`
	SendWelcomeEmail                              *BooleanText                `xml:"sendWelcomeEmail"`
	Site                                          *TextLiteral                `xml:"site"`
	SiteArchiveStatus                             *TextLiteral                `xml:"siteArchiveStatus"`
	Status                                        *TextLiteral                `xml:"status"`
	Tabs                                          *NetworkTabSet              `xml:"tabs"`
	UrlPathPrefix                                 *TextLiteral                `xml:"urlPathPrefix"`
	VerificationTemplate                          *TextLiteral                `xml:"verificationTemplate"`
	WelcomeTemplate                               *TextLiteral                `xml:"welcomeTemplate"`
}

// Branding is the colors, logo and page text of a network.
type Branding struct {
	LoginFooterText           *TextLiteral `xml:"loginFooterText"`
	LoginLogo                 *TextLiteral `xml:"loginLogo"`
	PageFooter                *TextLiteral `xml:"pageFooter"`
	PageHeader                *TextLiteral `xml:"pageHeader"`
	PrimaryColor              *TextLiteral `xml:"primaryColor"`
	PrimaryComplementColor    *TextLiteral `xml:"primaryComplementColor"`
	QuaternaryColor           *TextLiteral `xml:"quaternaryColor"`
	QuaternaryComplementColor *TextLiteral `xml:"quaternaryComplementColor"`
	SecondaryColor            *TextLiteral `xml:"secondaryColor"`
	TertiaryColor             *TextLiteral `xml:"tertiaryColor"`
	TertiaryComplementColor   *TextLiteral `xml:"tertiaryComplementColor"`
	ZeronaryColor             *TextLiteral `xml:"zeronaryColor"`
	ZeronaryComplementColor   *TextLiteral `xml:"zeronaryComplementColor"`
}

// CommunityRoles holds the role given to each kind of user of a network.
type CommunityRoles struct {
	CustomerUserRole *TextLiteral `xml:"customerUserRole"`
	EmployeeUserRole *TextLiteral `xml:"employeeUserRole"`
	PartnerUserRole  *TextLiteral `xml:"partnerUserRole"`
}

// NavigationLinkSet is the navigation menu of a network of API version 46.0
// or earlier.
type NavigationLinkSet struct {
	NavigationMenuItem []navigationMenus.NavigationMenuItem `xml:"navigationMenuItem"`
}

// NetworkAuthApiSettings configures the headless identity APIs of a network.
type NetworkAuthApiSettings struct {
	DoesForgotPasswordRequireAuth               *BooleanText                `xml:"doesForgotPasswordRequireAuth"`
	DoesPasswordLoginRequireAuth                *BooleanText                `xml:"doesPasswordLoginRequireAuth"`
	DoesPwdlessLoginRequireAuth                 *BooleanText                `xml:"doesPwdlessLoginRequireAuth"`
	DoesRegistrationRequireAuth                 *BooleanText                `xml:"doesRegistrationRequireAuth"`
	EmailTmplsAllowlist                         []NetworkEmailTmplAllowlist `xml:"emailTmplsAllowlist"`
	HeadlessDiscoveryExecutionUser              *TextLiteral                `xml:"headlessDiscoveryExecutionUser"`
	HeadlessDiscoveryHandler                    *TextLiteral                `xml:"headlessDiscoveryHandler"`
	IsFirstPartyAppsAllowed                     *BooleanText                `xml:"isFirstPartyAppsAllowed"`
	IsForgotPwdAllowed                          *BooleanText                `xml:"isForgotPwdAllowed"`
	IsForgotPwdEmailTemplateAllowlistingEnabled *BooleanText                `xml:"isForgotPwdEmailTemplateAllowlistingEnabled"`
	IsHeadlessUserRegistrationAllowed           *BooleanText                `xml:"isHeadlessUserRegistrationAllowed"`
	IsPwdlessLoginAllowed                       *BooleanText                `xml:"isPwdlessLoginAllowed"`
	IsRecaptchaRequiredForgotPwd                *BooleanText                `xml:"isRecaptchaRequiredForgotPwd"`
	IsRecaptchaRequiredPwdlessLogin             *BooleanText                `xml:"isRecaptchaRequiredPwdlessLogin"`
	IsRecaptchaRequiredRgstr                    *BooleanText                `xml:"isRecaptchaRequiredRgstr"`
	IsUniversalClientRgstrAllowed               *BooleanText                `xml:"isUniversalClientRgstrAllowed"`
	IsUserDisambiguationAllowedForgotPwd        *BooleanText                `xml:"isUserDisambiguationAllowedForgotPwd"`
	IsUserDisambiguationAllowedUsernamePwd      *BooleanText                `xml:"isUserDisambiguationAllowedUsernamePwd"`
	MaxPasswordResetAttempts                    *IntegerText                `xml:"maxPasswordResetAttempts"`
	RecaptchaScoreThreshold                     *TextLiteral                `xml:"recaptchaScoreThreshold"`
	RecaptchaSecretKey                          *TextLiteral                `xml:"recaptchaSecretKey"`
	RegistrationExecutionUser                   *TextLiteral                `xml:"registrationExecutionUser"`
	RegistrationHandler                         *TextLiteral                `xml:"registrationHandler"`
	RegistrationUserDefaultProfile              *TextLiteral                `xml:"registrationUserDefaultProfile"`
}

// NetworkEmailTmplAllowlist is an email template the headless forgot
// password API may send.
type NetworkEmailTmplAllowlist struct {
	EmailTemplate *TextLiteral `xml:"emailTemplate"`
}

// NetworkMemberGroup lists the profiles and permission sets whose users are
// members of a network.
type NetworkMemberGroup struct {
	PermissionSet []TextLiteral `xml:"permissionSet"`
	Profile       []TextLiteral `xml:"profile"`
}

// NetworkPageOverride says which pages of a network replace the standard
// ones.
type NetworkPageOverride struct {
	ChangePasswordPageOverrideSetting *TextLiteral `xml:"changePasswordPageOverrideSetting"`
	ForgotPasswordPageOverrideSetting *TextLiteral `xml:"forgotPasswordPageOverrideSetting"`
	HomePageOverrideSetting           *TextLiteral `xml:"homePageOverrideSetting"`
	LoginPageOverrideSetting          *TextLiteral `xml:"loginPageOverrideSetting"`
	SelfRegProfilePageOverrideSetting *TextLiteral `xml:"selfRegProfilePageOverrideSetting"`
}

// RecommendationAudience lists the audiences of a network's recommendations.
type RecommendationAudience struct {
	RecommendationAudienceDetails []RecommendationAudienceDetail `xml:"recommendationAudienceDetails"`
}

// RecommendationAudienceDetail is one audience of a network's
// recommendations.
type RecommendationAudienceDetail struct {
	AudienceCriteriaType  *TextLiteral `xml:"audienceCriteriaType"`
	AudienceCriteriaValue *TextLiteral `xml:"audienceCriteriaValue"`
	SetupName             *TextLiteral `xml:"setupName"`
}

// RecommendationDefinition lists the recommendations of a network.
type RecommendationDefinition struct {
	RecommendationDefinitionDetails []RecommendationDefinitionDetail `xml:"recommendationDefinitionDetails"`
}

// RecommendationDefinitionDetail is one recommendation of a network.
type RecommendationDefinitionDetail struct {
	ActionUrl                *TextLiteral             `xml:"actionUrl"`
	Description              *TextLiteral             `xml:"description"`
	LinkText                 *TextLiteral             `xml:"linkText"`
	ScheduledRecommendations *ScheduledRecommendation `xml:"scheduledRecommendations"`
	SetupName                *TextLiteral             `xml:"setupName"`
	Title                    *TextLiteral             `xml:"title"`
}

// ScheduledRecommendation lists when a recommendation is shown.
type ScheduledRecommendation struct {
	ScheduledRecommendationDetails []ScheduledRecommendationDetail `xml:"scheduledRecommendationDetails"`
}

// ScheduledRecommendationDetail shows a recommendation to an audience on a
// channel.
type ScheduledRecommendationDetail struct {
	Channel                *TextLiteral `xml:"channel"`
	Enabled                *BooleanText `xml:"enabled"`
	Rank                   *IntegerText `xml:"rank"`
	RecommendationAudience *TextLiteral `xml:"recommendationAudience"`
}

// ReputationLevelDefinitions lists the reputation levels of a network.
type ReputationLevelDefinitions struct {
	Level []ReputationLevel `xml:"level"`
}

// ReputationLevel is a reputation level of a network.
type ReputationLevel struct {
	Branding       *ReputationBranding `xml:"branding"`
	Label          *TextLiteral        `xml:"label"`
	LowerThreshold *TextLiteral        `xml:"lowerThreshold"`
}

// ReputationBranding is the image of a reputation level.
type ReputationBranding struct {
	SmallImage *TextLiteral `xml:"smallImage"`
}

// ReputationPointsRules lists the points a network gives for each event.
type ReputationPointsRules struct {
	PointsRule []ReputationPointsRule `xml:"pointsRule"`
}

// ReputationPointsRule is the points a network gives for an event.
type ReputationPointsRule struct {
	EventType *TextLiteral `xml:"eventType"`
	Points    *IntegerText `xml:"points"`
}

// NetworkTabSet lists the tabs of a network.
type NetworkTabSet struct {
	CustomTab   []TextLiteral `xml:"customTab"`
	DefaultTab  *TextLiteral  `xml:"defaultTab"`
	StandardTab []TextLiteral `xml:"standardTab"`
}

func (c *Network) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *Network) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*Network, error) {
	p := &Network{}
	return p, metadata.ParseMetadataXml(p, path)
}
