package translations

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

func roundTrip(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fr.translation")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	translation, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	written, err := internal.Marshal(translation)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}

// A translation an org retrieved is written back as the org wrote it: its
// untranslated values as comments and its nil names with the xsi namespace
// on the root element.
func TestTranslationsRoundTripKeepsARetrievedTranslation(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "fr.translation"))
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, string(content))
}

// A file with every element of the WSDL's Translations and the types in it,
// each once, keeps them all.
func TestTranslationsRoundTripKeepsEveryElement(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "every-element.translation"))
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, string(content))
}
