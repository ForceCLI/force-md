package participantRoles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata/participantRoles"
	"github.com/ForceCLI/force-md/repo"
)

// A participant role file is read as its own type, and reading and writing it keeps every
// element.
func TestParticipantRoleRoundTripKeepsEveryElement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Editor.participantRole")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<ParticipantRole xmlns="http://soap.sforce.com/2006/04/metadata">
    <defaultAccessLevel>Edit</defaultAccessLevel>
    <isActive>true</isActive>
    <masterLabel>Application Editor</masterLabel>
    <parentObject>IndividualApplication</parentObject>
</ParticipantRole>
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := repo.MetadataFromPath(path)
	if err != nil {
		t.Fatalf("MetadataFromPath: %v", err)
	}
	component, ok := parsed.(*participantRoles.ParticipantRole)
	if !ok {
		t.Fatalf("read as %T, not *participantRoles.ParticipantRole", parsed)
	}
	written, err := internal.Marshal(component)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(written) != content {
		t.Errorf("round trip changed the file:\n%s", written)
	}
}
