package lightningOutApps

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const app = `<?xml version="1.0" encoding="UTF-8"?>
<LightningOutApp xmlns="http://soap.sforce.com/2006/04/metadata">
    <applicationName>Lightning Out App</applicationName>
    <components>
        <component>
            <componentName>c-account-list</componentName>
        </component>
        <component>
            <componentName>cpm-pay-button</componentName>
        </component>
    </components>
    <allowedDomains>
        <domain><hostDomain>http://localhost:5174</hostDomain></domain>
        <domain><hostDomain>https://www.example.com</hostDomain></domain>
    </allowedDomains>
    <isEnabled>true</isEnabled>
    <runtime>CLWR</runtime>
</LightningOutApp>
`

func TestOpenReadsApp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Lightning_Out_App.lightningOutApp-meta.xml")
	if err := os.WriteFile(path, []byte(app), 0644); err != nil {
		t.Fatal(err)
	}
	a, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if a.ApplicationName == nil || a.ApplicationName.String() != "Lightning Out App" {
		t.Errorf("ApplicationName = %+v", a.ApplicationName)
	}
	if a.IsEnabled == nil || a.IsEnabled.Text != "true" {
		t.Errorf("IsEnabled = %+v", a.IsEnabled)
	}
	if a.Runtime == nil || a.Runtime.String() != "CLWR" {
		t.Errorf("Runtime = %+v", a.Runtime)
	}
	if got, want := a.ComponentNames(), []string{"c-account-list", "cpm-pay-button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ComponentNames = %v, want %v", got, want)
	}
	if got, want := a.HostDomains(), []string{"http://localhost:5174", "https://www.example.com"}; !reflect.DeepEqual(got, want) {
		t.Errorf("HostDomains = %v, want %v", got, want)
	}
}
