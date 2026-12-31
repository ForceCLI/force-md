package slackapps

import (
	"encoding/xml"
	"fmt"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/metadata/helpers"
	"github.com/ForceCLI/force-md/registry"
)

const NAME = "SlackApp"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// SlackApp represents the SlackApp metadata type. The accompanying
// .slackapp file (YAML, holding the app's command/shortcut/event handler
// definitions) sits next to the .slackapp-meta.xml file in the slackapps
// directory. Files() reads it from beside the file the app was opened from
// and writes it with the metadata file.
type SlackApp struct {
	metadata.MetadataInfo
	XMLName xml.Name `xml:"SlackApp"`
	Xmlns   string   `xml:"xmlns,attr"`

	ApiVersion *struct {
		Text string `xml:",chardata"`
	} `xml:"apiVersion,omitempty"`
	AppDisplayNameOverride *struct {
		Text string `xml:",chardata"`
	} `xml:"appDisplayNameOverride,omitempty"`
	AppKey *struct {
		Text string `xml:",chardata"`
	} `xml:"appKey,omitempty"`
	AppToken *struct {
		Text string `xml:",chardata"`
	} `xml:"appToken,omitempty"`
	BotDisplayNameOverride *struct {
		Text string `xml:",chardata"`
	} `xml:"botDisplayNameOverride,omitempty"`
	BotScopes *struct {
		Text string `xml:",chardata"`
	} `xml:"botScopes,omitempty"`
	ClientKey *struct {
		Text string `xml:",chardata"`
	} `xml:"clientKey,omitempty"`
	ClientSecret *struct {
		Text string `xml:",chardata"`
	} `xml:"clientSecret,omitempty"`
	IsProtected *struct {
		Text string `xml:",chardata"`
	} `xml:"isProtected,omitempty"`
	LastSyncError *struct {
		Text string `xml:",chardata"`
	} `xml:"lastSyncError,omitempty"`
	LastSyncTimestamp *struct {
		Text string `xml:",chardata"`
	} `xml:"lastSyncTimestamp,omitempty"`
	MasterLabel *struct {
		Text string `xml:",chardata"`
	} `xml:"masterLabel,omitempty"`
	SigningSecret *struct {
		Text string `xml:",chardata"`
	} `xml:"signingSecret,omitempty"`
	SlackAppTemplateId *struct {
		Text string `xml:",chardata"`
	} `xml:"slackAppTemplateId,omitempty"`
	SyncStatus *struct {
		Text string `xml:",chardata"`
	} `xml:"syncStatus,omitempty"`
	UserScopes *struct {
		Text string `xml:",chardata"`
	} `xml:"userScopes,omitempty"`
	VersionHash *struct {
		Text string `xml:",chardata"`
	} `xml:"versionHash,omitempty"`

	AppDefinition []byte `xml:"-"`
	SourcePath    string `xml:"-"`
}

func (s *SlackApp) SetMetadata(m metadata.MetadataInfo) {
	s.MetadataInfo = m
}

func Open(path string) (*SlackApp, error) {
	p := &SlackApp{}
	if err := metadata.ParseMetadataXml(p, path); err != nil {
		return nil, err
	}
	p.SourcePath = path
	return p, nil
}

// Files returns the .slackapp-meta.xml file and the .slackapp file. Both
// formats use the same file names.
func (s *SlackApp) Files(format metadata.Format) (map[string][]byte, error) {
	name := s.MetadataInfo.Name()
	if name == "" {
		return nil, fmt.Errorf("slack app name is empty")
	}
	if s.AppDefinition == nil {
		s.AppDefinition = helpers.LoadCompanionFile(s.SourcePath, "-meta.xml", ".slackapp")
	}
	xmlContent, err := internal.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal slack app metadata: %w", err)
	}
	switch format {
	case metadata.SourceFormat, metadata.MetadataFormat:
		return helpers.GenerateMetadataFilePaths(registry.GetCanonicalDirectoryName(NAME), string(name), ".slackapp-meta.xml", ".slackapp", xmlContent, s.AppDefinition), nil
	default:
		return nil, fmt.Errorf("unsupported format: %v", format)
	}
}

func (s *SlackApp) Type() metadata.MetadataType {
	return NAME
}
