package slackapps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ForceCLI/force-md/metadata"
)

const sampleMetadataXML = `<?xml version="1.0" encoding="UTF-8"?>
<SlackApp xmlns="http://soap.sforce.com/2006/04/metadata">
    <appKey>*</appKey>
    <appToken>*</appToken>
    <botScopes>chat:write,chat:write.public</botScopes>
    <clientKey>*</clientKey>
    <clientSecret>*</clientSecret>
    <isProtected>false</isProtected>
    <masterLabel>Apex Example</masterLabel>
    <signingSecret>*</signingSecret>
    <userScopes>im:read,im:write</userScopes>
</SlackApp>
`

func TestOpen_ParsesSlackAppMetadataXml(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ApexExample.slackapp-meta.xml")
	if err := os.WriteFile(path, []byte(sampleMetadataXML), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	app, err := Open(path)
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}

	if app.MasterLabel == nil || app.MasterLabel.Text != "Apex Example" {
		t.Errorf("MasterLabel = %+v, want %q", app.MasterLabel, "Apex Example")
	}
	if app.AppKey == nil || app.AppKey.Text != "*" {
		t.Errorf("AppKey = %+v, want %q", app.AppKey, "*")
	}
	if app.BotScopes == nil || !strings.Contains(app.BotScopes.Text, "chat:write") {
		t.Errorf("BotScopes = %+v, want non-nil containing chat:write", app.BotScopes)
	}
	if app.UserScopes == nil || !strings.Contains(app.UserScopes.Text, "im:read") {
		t.Errorf("UserScopes = %+v, want non-nil containing im:read", app.UserScopes)
	}
	if app.IsProtected == nil || app.IsProtected.Text != "false" {
		t.Errorf("IsProtected = %+v, want non-nil 'false'", app.IsProtected)
	}
	if got, want := app.Type(), "SlackApp"; string(got) != want {
		t.Errorf("Type() = %q, want %q", got, want)
	}
}

// Reading and writing a Slack app keeps every element of the type, and the
// .slackapp file beside it.
func TestSlackAppRoundTripKeepsEveryElement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ApexExample.slackapp-meta.xml")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<SlackApp xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>66.0</apiVersion>
    <appDisplayNameOverride>Apex Example App</appDisplayNameOverride>
    <appKey>*</appKey>
    <appToken>*</appToken>
    <botDisplayNameOverride>Apex Bot</botDisplayNameOverride>
    <botScopes>chat:write</botScopes>
    <clientKey>*</clientKey>
    <clientSecret>*</clientSecret>
    <isProtected>false</isProtected>
    <lastSyncError>none</lastSyncError>
    <lastSyncTimestamp>2026-12-31T00:00:00.000Z</lastSyncTimestamp>
    <masterLabel>Apex Example</masterLabel>
    <signingSecret>*</signingSecret>
    <slackAppTemplateId>T1</slackAppTemplateId>
    <syncStatus>Synced</syncStatus>
    <userScopes>im:read</userScopes>
    <versionHash>abc</versionHash>
</SlackApp>
`
	body := "description: Apex Example\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ApexExample.slackapp"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	app, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	files, err := app.Files(metadata.MetadataFormat)
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if got := string(files["slackapps/ApexExample.slackapp-meta.xml"]); got != content {
		t.Errorf("round trip changed the meta file:\n%s", got)
	}
	if got := string(files["slackapps/ApexExample.slackapp"]); got != body {
		t.Errorf("round trip changed the .slackapp file:\n%s", got)
	}
}

// An element the file leaves out is written as left out, not as an empty
// element.
func TestSlackAppWritesNoElementItsFileLacks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Empty.slackapp-meta.xml")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<SlackApp xmlns="http://soap.sforce.com/2006/04/metadata">
    <masterLabel>Empty</masterLabel>
</SlackApp>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	app, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	app.AppDefinition = []byte{}
	files, err := app.Files(metadata.MetadataFormat)
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if got := string(files["slackapps/Empty.slackapp-meta.xml"]); got != content {
		t.Errorf("Files wrote elements the file lacks:\n%s", got)
	}
}
