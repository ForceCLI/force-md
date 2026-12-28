package lightningOutApps

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "LightningOutApp"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// LightningOutApp is a Lightning Out 2.0 app (API 65.0 and later): the
// Lightning web components a page outside Salesforce may embed, and the
// origins of the pages that may embed them. Its file name is the app's
// developer name.
type LightningOutApp struct {
	metadata.MetadataInfo
	XMLName         xml.Name                    `xml:"LightningOutApp"`
	Xmlns           string                      `xml:"xmlns,attr"`
	AllowedDomains  []LightningOutAppDomains    `xml:"allowedDomains"`
	ApplicationName *TextLiteral                `xml:"applicationName"`
	Components      []LightningOutAppComponents `xml:"components"`
	IsEnabled       *BooleanText                `xml:"isEnabled"`
	IsProtected     *BooleanText                `xml:"isProtected"`
	Runtime         *TextLiteral                `xml:"runtime"`
}

// LightningOutAppDomains lists the origins whose pages may embed the app.
type LightningOutAppDomains struct {
	Domain []LightningOutAppDomain `xml:"domain"`
}

// LightningOutAppDomain is one origin, such as https://www.example.com.
type LightningOutAppDomain struct {
	HostDomain TextLiteral `xml:"hostDomain"`
}

// LightningOutAppComponents lists the components the app exposes.
type LightningOutAppComponents struct {
	Component []LightningOutAppComponent `xml:"component"`
}

// LightningOutAppComponent is one Lightning web component, named as its
// element on the host page (c-my-component).
type LightningOutAppComponent struct {
	ComponentName TextLiteral `xml:"componentName"`
}

func (c *LightningOutApp) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *LightningOutApp) Type() metadata.MetadataType {
	return NAME
}

// HostDomains returns the origins listed in allowedDomains, in file order.
func (c *LightningOutApp) HostDomains() []string {
	var domains []string
	for _, list := range c.AllowedDomains {
		for _, domain := range list.Domain {
			domains = append(domains, domain.HostDomain.String())
		}
	}
	return domains
}

// ComponentNames returns the names listed in components, in file order.
func (c *LightningOutApp) ComponentNames() []string {
	var names []string
	for _, list := range c.Components {
		for _, component := range list.Component {
			names = append(names, component.ComponentName.String())
		}
	}
	return names
}

func Open(path string) (*LightningOutApp, error) {
	p := &LightningOutApp{}
	return p, metadata.ParseMetadataXml(p, path)
}
