package viewdefinitions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/metadata"
)

const sampleMetadataXML = `<?xml version="1.0" encoding="UTF-8"?>
<ViewDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>54.0</apiVersion>
    <isProtected>false</isProtected>
    <masterLabel>App Home</masterLabel>
    <targetType>slack</targetType>
</ViewDefinition>
`

func TestOpen_ParsesViewDefinitionMetadataXml(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app_home.view-meta.xml")
	if err := os.WriteFile(path, []byte(sampleMetadataXML), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	v, err := Open(path)
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}

	if v.MasterLabel == nil || v.MasterLabel.Text != "App Home" {
		t.Errorf("MasterLabel = %+v, want %q", v.MasterLabel, "App Home")
	}
	if v.TargetType == nil || v.TargetType.Text != "slack" {
		t.Errorf("TargetType = %+v, want non-nil 'slack'", v.TargetType)
	}
	if v.ApiVersion == nil || v.ApiVersion.Text != "54.0" {
		t.Errorf("ApiVersion = %+v, want non-nil '54.0'", v.ApiVersion)
	}
	if v.IsProtected == nil || v.IsProtected.Text != "false" {
		t.Errorf("IsProtected = %+v, want non-nil 'false'", v.IsProtected)
	}
	if got, want := v.Type(), "ViewDefinition"; string(got) != want {
		t.Errorf("Type() = %q, want %q", got, want)
	}
}

// Reading and writing a view definition keeps every element of the type, and
// the .view file beside it.
func TestViewDefinitionRoundTripKeepsEveryElement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app_home.view-meta.xml")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<ViewDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>66.0</apiVersion>
    <description>The app home</description>
    <isProtected>false</isProtected>
    <masterLabel>App Home</masterLabel>
    <targetType>slack</targetType>
</ViewDefinition>
`
	body := "description: App Home\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app_home.view"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	view, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	files, err := view.Files(metadata.MetadataFormat)
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if got := string(files["viewdefinitions/app_home.view-meta.xml"]); got != content {
		t.Errorf("round trip changed the meta file:\n%s", got)
	}
	if got := string(files["viewdefinitions/app_home.view"]); got != body {
		t.Errorf("round trip changed the .view file:\n%s", got)
	}
}

// An element the file leaves out is written as left out, not as an empty
// element.
func TestViewDefinitionWritesNoElementItsFileLacks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.view-meta.xml")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<ViewDefinition xmlns="http://soap.sforce.com/2006/04/metadata">
    <targetType>slack</targetType>
</ViewDefinition>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	view, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	view.View = []byte{}
	files, err := view.Files(metadata.MetadataFormat)
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if got := string(files["viewdefinitions/empty.view-meta.xml"]); got != content {
		t.Errorf("Files wrote elements the file lacks:\n%s", got)
	}
}
