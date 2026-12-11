package sharingSet

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenReadsEveryProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Portal_Access.sharingSet-meta.xml")
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<SharingSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <accessMappings>
        <accessLevel>Read</accessLevel>
        <object>Case</object>
        <objectField>Account</objectField>
        <userField>Account</userField>
    </accessMappings>
    <name>Portal Access</name>
    <profiles>customer community plus login user</profiles>
    <profiles>partner community user</profiles>
</SharingSet>
`
	if err := os.WriteFile(path, []byte(xml), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Profiles) != 2 || set.Profiles[0].Text != "customer community plus login user" || set.Profiles[1].Text != "partner community user" {
		t.Fatalf("profiles = %+v", set.Profiles)
	}
	if len(set.AccessMappings) != 1 || set.AccessMappings[0].Object.Text != "Case" || set.AccessMappings[0].ObjectField.Text != "Account" {
		t.Fatalf("access mappings = %+v", set.AccessMappings)
	}
}
