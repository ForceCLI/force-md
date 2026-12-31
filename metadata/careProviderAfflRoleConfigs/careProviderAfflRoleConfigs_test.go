package careProviderAfflRoleConfigs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/careProviderAfflRoleConfigs"
	"github.com/ForceCLI/force-md/repo"
)

// A care provider affiliation role config file is read as its own type, and reading and writing it keeps every
// element.
func TestCareProviderAfflRoleConfigRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Attending.careProviderAfflRoleConfig")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<CareProviderAfflRoleConfig xmlns="http://soap.sforce.com/2006/04/metadata">
    <affiliationType>HospitalAffiliation</affiliationType>
    <isProtected>false</isProtected>
    <masterLabel>Attending</masterLabel>
    <providerRole>Attending Physician</providerRole>
</CareProviderAfflRoleConfig>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*careProviderAfflRoleConfigs.CareProviderAfflRoleConfig)
	if !ok {
		t.Fatalf("read as %T, not *careProviderAfflRoleConfigs.CareProviderAfflRoleConfig", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
