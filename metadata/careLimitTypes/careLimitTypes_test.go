package careLimitTypes_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/careLimitTypes"
	"github.com/ForceCLI/force-md/repo"
)

// A care limit type file is read as its own type, and reading and writing it keeps every
// element.
func TestCareLimitTypeRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Visits.careLimitType")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<CareLimitType xmlns="http://soap.sforce.com/2006/04/metadata">
    <isProtected>false</isProtected>
    <limitType>Visit</limitType>
    <masterLabel>Visits &amp; Calls</masterLabel>
    <metricType>Amount</metricType>
</CareLimitType>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*careLimitTypes.CareLimitType)
	if !ok {
		t.Fatalf("read as %T, not *careLimitTypes.CareLimitType", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
