package lwc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

// A component file an org retrieved, with a final newline added, and one
// with every element of the WSDL's LightningComponentBundle that a file
// holds are written as they were read. An org refuses a file with ai or
// isExplicitImport, and a bundle's files are its lwcResources.
func TestLightningComponentBundleRoundTripKeepsRetrievedFiles(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("testdata", "*.js-meta.xml"))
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
