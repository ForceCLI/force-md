package aura

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// An application bundle's file an org retrieved and a bundle file with every
// element of the WSDL's AuraDefinitionBundle that a file holds are written as
// they were read.
func TestAuraDefinitionBundleRoundTripKeepsRetrievedFiles(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("testdata", "*-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no files in testdata")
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
