package viewdefinitions

import (
	"encoding/xml"
	"fmt"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/metadata/helpers"
	"github.com/ForceCLI/force-md/registry"
)

const NAME = "ViewDefinition"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// ViewDefinition represents the ViewDefinition metadata type used by
// Slack apps. The accompanying .view file (YAML, holding the block-kit
// component tree) sits next to the .view-meta.xml file in the
// viewdefinitions directory and is read separately by consumers.
type ViewDefinition struct {
	metadata.MetadataInfo
	XMLName xml.Name `xml:"ViewDefinition"`
	Xmlns   string   `xml:"xmlns,attr"`

	ApiVersion *struct {
		Text string `xml:",chardata"`
	} `xml:"apiVersion,omitempty"`
	Description *struct {
		Text string `xml:",chardata"`
	} `xml:"description,omitempty"`
	IsProtected *struct {
		Text string `xml:",chardata"`
	} `xml:"isProtected,omitempty"`
	MasterLabel *struct {
		Text string `xml:",chardata"`
	} `xml:"masterLabel,omitempty"`
	TargetType *struct {
		Text string `xml:",chardata"`
	} `xml:"targetType,omitempty"`

	// View is the content of the .view file beside the .view-meta.xml file
	View       []byte `xml:"-"`
	SourcePath string `xml:"-"`
}

func (v *ViewDefinition) SetMetadata(m metadata.MetadataInfo) {
	v.MetadataInfo = m
}

func Open(path string) (*ViewDefinition, error) {
	p := &ViewDefinition{}
	if err := metadata.ParseMetadataXml(p, path); err != nil {
		return nil, err
	}
	p.SourcePath = path
	return p, nil
}

// Files returns the .view-meta.xml file and the .view file. Both formats use
// the same file names.
func (v *ViewDefinition) Files(format metadata.Format) (map[string][]byte, error) {
	name := v.MetadataInfo.Name()
	if name == "" {
		return nil, fmt.Errorf("view definition name is empty")
	}
	if v.View == nil {
		v.View = helpers.LoadCompanionFile(v.SourcePath, "-meta.xml", ".view")
	}
	xmlContent, err := internal.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal view definition metadata: %w", err)
	}
	switch format {
	case metadata.SourceFormat, metadata.MetadataFormat:
		return helpers.GenerateMetadataFilePaths(registry.GetCanonicalDirectoryName(NAME), string(name), ".view-meta.xml", ".view", xmlContent, v.View), nil
	default:
		return nil, fmt.Errorf("unsupported format: %v", format)
	}
}

func (v *ViewDefinition) Type() metadata.MetadataType {
	return NAME
}
