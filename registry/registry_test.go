package registry

import "testing"

func TestGetSourceChildPath(t *testing.T) {
	tests := []struct {
		childType string
		name      string
		want      string
		wantOK    bool
	}{
		{"CustomField", "Widget__c.Key__c", "objects/Widget__c/fields/Key__c.field-meta.xml", true},
		{"CustomField", "Widget__c.Key__c.field", "objects/Widget__c/fields/Key__c.field-meta.xml", true},
		{"FieldSet", "Account.Summary", "objects/Account/fieldSets/Summary.fieldSet-meta.xml", true},
		{"ListView", "Widget__c.All", "objects/Widget__c/listViews/All.listView-meta.xml", true},
		{"CustomFieldTranslation", "Widget__c-en_US.Key__c", "objectTranslations/Widget__c-en_US/Key__c.fieldTranslation-meta.xml", true},
		{"WorkflowRule", "Account.Rule", "", false},
		{"ApexClass", "Widget", "", false},
		{"CustomField", "Key__c", "", false},
	}
	for _, tt := range tests {
		got, ok := GetSourceChildPath(tt.childType, tt.name)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("GetSourceChildPath(%q, %q) = %q, %v; want %q, %v", tt.childType, tt.name, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestLightningOutMetadataTypes(t *testing.T) {
	for _, tt := range []struct {
		metadataType, directory, suffix string
	}{
		{"CorsWhitelistOrigin", "corsWhitelistOrigins", "corsWhitelistOrigin"},
		{"LightningOutApp", "lightningOutApps", "lightningOutApp"},
	} {
		if got := GetMetadataDirectory(tt.metadataType); got != tt.directory {
			t.Errorf("GetMetadataDirectory(%q) = %q, want %q", tt.metadataType, got, tt.directory)
		}
		if got := GetMetadataSuffix(tt.metadataType); got != tt.suffix {
			t.Errorf("GetMetadataSuffix(%q) = %q, want %q", tt.metadataType, got, tt.suffix)
		}
	}
}
