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
	if got := n.NetworkMemberGroups.PermissionSet[1].Text; got != "Portal_Reports" {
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
