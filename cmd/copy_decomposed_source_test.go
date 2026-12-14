package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopySourceToSourceKeepsChildComponentsUnderTheirParent(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	files := map[string]string{
		"objects/Widget__c/Widget__c.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Widget</label>
</CustomObject>
`,
		"objects/Widget__c/fields/Key__c.field-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata">
    <fullName>Key__c</fullName>
    <label>Key</label>
    <type>Text</type>
    <length>40</length>
</CustomField>
`,
		"objects/Widget__c/fieldSets/Summary.fieldSet-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<FieldSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <fullName>Summary</fullName>
    <description>Summary</description>
    <label>Summary</label>
</FieldSet>
`,
		"objects/Widget__c/listViews/All.listView-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<ListView xmlns="http://soap.sforce.com/2006/04/metadata">
    <fullName>All</fullName>
    <filterScope>Everything</filterScope>
    <label>All</label>
</ListView>
`,
		"objects/Widget__c/sharingReasons/Auditor__c.sharingReason-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<SharingReason xmlns="http://soap.sforce.com/2006/04/metadata">
    <fullName>Auditor__c</fullName>
    <label>Auditor</label>
</SharingReason>
`,
		"objectTranslations/Widget__c-en_US/Widget__c-en_US.objectTranslation-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObjectTranslation xmlns="http://soap.sforce.com/2006/04/metadata">
</CustomObjectTranslation>
`,
		"objectTranslations/Widget__c-en_US/Key__c.fieldTranslation-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomFieldTranslation xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Key</label>
    <name>Key__c</name>
</CustomFieldTranslation>
`,
	}
	for relativePath, content := range files {
		path := filepath.Join(sourceDir, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := CopyMetadata(sourceDir, targetDir, "source", ""); err != nil {
		t.Fatalf("CopyMetadata: %v", err)
	}

	for relativePath := range files {
		if _, err := os.Stat(filepath.Join(targetDir, filepath.FromSlash(relativePath))); err != nil {
			t.Errorf("%s not written: %v", relativePath, err)
		}
	}
	flat, err := filepath.Glob(filepath.Join(targetDir, "objects", "*.*-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(flat) > 0 {
		t.Errorf("child components written directly in objects/: %v", flat)
	}
}
