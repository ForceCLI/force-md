package permissionset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// Two permission sets an org retrieved, and one with every element of the
// WSDL's PermissionSet and the dataspaceScopes and userLicense an org reads
// outside it, are written as they were read.
func TestPermissionSetRoundTripKeepsRetrievedFiles(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("testdata", "*.permissionset"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		p, err := Open(path)
		if err != nil {
			t.Fatalf("Open %s: %v", path, err)
		}
		got, err := internal.Marshal(p)
		if err != nil {
			t.Fatalf("Marshal %s: %v", path, err)
		}
		if string(got) != string(want) {
			t.Errorf("round trip changed %s:\n%s", path, got)
		}
	}
}
