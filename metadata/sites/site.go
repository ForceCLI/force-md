package site

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "CustomSite"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// CustomSite is a Salesforce site, stored as sites/<Name>.site. Its elements
// are those of the WSDL's CustomSite and those an org also reads
// (allowGuestPaymentsApi, cspUpgradeInsecureRequests, customWebAddress,
// requireHttps, requireInsecurePortalAccess, rootComponent), in the order an
// org writes them.
type CustomSite struct {
	metadata.MetadataInfo
	XMLName                                   xml.Name                 `xml:"CustomSite"`
	Xmlns                                     string                   `xml:"xmlns,attr"`
	Active                                    *BooleanText             `xml:"active"`
	AllowGuestPaymentsApi                     *BooleanText             `xml:"allowGuestPaymentsApi"`
	AllowHomePage                             *BooleanText             `xml:"allowHomePage"`
	AllowStandardAnswersPages                 *BooleanText             `xml:"allowStandardAnswersPages"`
	AllowStandardIdeasPages                   *BooleanText             `xml:"allowStandardIdeasPages"`
	AllowStandardLookups                      *BooleanText             `xml:"allowStandardLookups"`
	AllowStandardPortalPages                  *BooleanText             `xml:"allowStandardPortalPages"`
	AllowStandardSearch                       *BooleanText             `xml:"allowStandardSearch"`
	AnalyticsTrackingCode                     *TextLiteral             `xml:"analyticsTrackingCode"`
	AuthorizationRequiredPage                 *TextLiteral             `xml:"authorizationRequiredPage"`
	BandwidthExceededPage                     *TextLiteral             `xml:"bandwidthExceededPage"`
	BrowserXssProtection                      *BooleanText             `xml:"browserXssProtection"`
	CachePublicVisualforcePagesInProxyServers *BooleanText             `xml:"cachePublicVisualforcePagesInProxyServers"`
	ChangePasswordPage                        *TextLiteral             `xml:"changePasswordPage"`
	ChatterAnswersForgotPasswordConfirmPage   *TextLiteral             `xml:"chatterAnswersForgotPasswordConfirmPage"`
	ChatterAnswersForgotPasswordPage          *TextLiteral             `xml:"chatterAnswersForgotPasswordPage"`
	ChatterAnswersHelpPage                    *TextLiteral             `xml:"chatterAnswersHelpPage"`
	ChatterAnswersLoginPage                   *TextLiteral             `xml:"chatterAnswersLoginPage"`
	ChatterAnswersRegistrationPage            *TextLiteral             `xml:"chatterAnswersRegistrationPage"`
	ClickjackProtectionLevel                  *TextLiteral             `xml:"clickjackProtectionLevel"`
	ContentSniffingProtection                 *BooleanText             `xml:"contentSniffingProtection"`
	CspUpgradeInsecureRequests                *BooleanText             `xml:"cspUpgradeInsecureRequests"`
	CustomWebAddress                          *TextLiteral             `xml:"customWebAddress"`
	CustomWebAddresses                        []SiteWebAddress         `xml:"customWebAddresses"`
	Description                               *TextLiteral             `xml:"description"`
	EnableAuraRequests                        *BooleanText             `xml:"enableAuraRequests"`
	FavoriteIcon                              *TextLiteral             `xml:"favoriteIcon"`
	FileNotFoundPage                          *TextLiteral             `xml:"fileNotFoundPage"`
	ForgotPasswordPage                        *TextLiteral             `xml:"forgotPasswordPage"`
	GenericErrorPage                          *TextLiteral             `xml:"genericErrorPage"`
	GuestProfile                              *TextLiteral             `xml:"guestProfile"`
	InMaintenancePage                         *TextLiteral             `xml:"inMaintenancePage"`
	InactiveIndexPage                         *TextLiteral             `xml:"inactiveIndexPage"`
	IndexPage                                 *TextLiteral             `xml:"indexPage"`
	MasterLabel                               *TextLiteral             `xml:"masterLabel"`
	MyProfilePage                             *TextLiteral             `xml:"myProfilePage"`
	Portal                                    *TextLiteral             `xml:"portal"`
	RedirectToCustomDomain                    *BooleanText             `xml:"redirectToCustomDomain"`
	ReferrerPolicyOriginWhenCrossOrigin       *BooleanText             `xml:"referrerPolicyOriginWhenCrossOrigin"`
	RequireHttps                              *BooleanText             `xml:"requireHttps"`
	RequireInsecurePortalAccess               *BooleanText             `xml:"requireInsecurePortalAccess"`
	RobotsTxtPage                             *TextLiteral             `xml:"robotsTxtPage"`
	RootComponent                             *TextLiteral             `xml:"rootComponent"`
	SelfRegPage                               *TextLiteral             `xml:"selfRegPage"`
	ServerIsDown                              *TextLiteral             `xml:"serverIsDown"`
	SiteAdmin                                 *TextLiteral             `xml:"siteAdmin"`
	SiteGuestRecordDefaultOwner               *TextLiteral             `xml:"siteGuestRecordDefaultOwner"`
	SiteIframeWhiteListUrls                   []SiteIframeWhiteListUrl `xml:"siteIframeWhiteListUrls"`
	SiteRedirectMappings                      []SiteRedirectMapping    `xml:"siteRedirectMappings"`
	SiteTemplate                              *TextLiteral             `xml:"siteTemplate"`
	SiteType                                  *TextLiteral             `xml:"siteType"`
	Subdomain                                 *TextLiteral             `xml:"subdomain"`
	UrlPathPrefix                             *TextLiteral             `xml:"urlPathPrefix"`
}

// SiteWebAddress is a custom web address of a site.
type SiteWebAddress struct {
	Certificate *TextLiteral `xml:"certificate"`
	DomainName  *TextLiteral `xml:"domainName"`
	Primary     *BooleanText `xml:"primary"`
}

// SiteIframeWhiteListUrl is a domain allowed to frame a site's pages.
type SiteIframeWhiteListUrl struct {
	Url *TextLiteral `xml:"url"`
}

// SiteRedirectMapping redirects requests for a URL of a site.
type SiteRedirectMapping struct {
	Action    *TextLiteral `xml:"action"`
	IsActive  *BooleanText `xml:"isActive"`
	IsDynamic *BooleanText `xml:"isDynamic"`
	Source    *TextLiteral `xml:"source"`
	Target    *TextLiteral `xml:"target"`
}

func (c *CustomSite) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *CustomSite) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*CustomSite, error) {
	p := &CustomSite{}
	return p, metadata.ParseMetadataXml(p, path)
}
