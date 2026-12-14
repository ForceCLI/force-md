package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyWritesContentFileBesideMetadataFile(t *testing.T) {
	tests := []struct {
		name     string
		dir      string
		metaFile string
		content  string
		meta     string
		body     string
	}{
		{
			name:     "SlackApp",
			dir:      "slackapps",
			metaFile: "ApexExample.slackapp-meta.xml",
			content:  "ApexExample.slackapp",
			meta: `<?xml version="1.0" encoding="UTF-8"?>
<SlackApp xmlns="http://soap.sforce.com/2006/04/metadata">
    <appKey>*</appKey>
    <appToken>*</appToken>
    <clientKey>*</clientKey>
    <clientSecret>*</clientSecret>
    <masterLabel>Apex Example</masterLabel>
    <signingSecret>*</signingSecret>
</SlackApp>
`,
			body: "description: Apex Example\ncommands:\n  /hello:\n    action:\n      definition: apex__action__HelloHandler\n",
		},
		{
			name:     "ViewDefinition",
			dir:      "viewdefinitions",
			metaFile: "app_home.view-meta.xml",
			content:  "app_home.view",
			meta: `<?xml version="1.0" encoding="UTF-8"?>
<ViewDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>54.0</apiVersion>
    <masterLabel>App Home</masterLabel>
    <targetType>slack</targetType>
</ViewDefinition>
`,
			body: "description: App Home\nschema:\n  properties: {}\n",
		},
	}

	for _, tt := range tests {
		for _, format := range []string{"source", "metadata"} {
			t.Run(tt.name+"/"+format, func(t *testing.T) {
				sourceDir := t.TempDir()
				targetDir := t.TempDir()
				typeDir := filepath.Join(sourceDir, tt.dir)
				if err := os.MkdirAll(typeDir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(typeDir, tt.metaFile), []byte(tt.meta), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(typeDir, tt.content), []byte(tt.body), 0644); err != nil {
					t.Fatal(err)
				}

				if err := CopyMetadata(sourceDir, targetDir, format, ""); err != nil {
					t.Fatalf("CopyMetadata: %v", err)
				}

				got, err := os.ReadFile(filepath.Join(targetDir, tt.dir, tt.content))
				if err != nil {
					t.Fatalf("content file not copied: %v", err)
				}
				if string(got) != tt.body {
					t.Errorf("content = %q, want %q", got, tt.body)
				}
				if _, err := os.Stat(filepath.Join(targetDir, tt.dir, tt.metaFile)); err != nil {
					t.Errorf("metadata file not copied: %v", err)
				}
			})
		}
	}
}
