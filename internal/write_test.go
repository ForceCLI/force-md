package internal_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	. "github.com/ForceCLI/force-md/internal"
)

func TestSelfClosing(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
	}{
		{
			name:     "simple empty tag",
			input:    []byte(`<x></x>`),
			expected: []byte(`<x/>`),
		},
		{
			name:     "empty tag with attributes",
			input:    []byte(`<x attr="blah"></x>`),
			expected: []byte(`<x attr="blah"/>`),
		},
		{
			name:     "non-empty tag should not change",
			input:    []byte(`<x>contents</x>`),
			expected: []byte(`<x>contents</x>`),
		},
		{
			name:     "empty tag with whitespace",
			input:    []byte(`<tag>  </tag>`),
			expected: []byte(`<tag/>`),
		},
		{
			name:     "empty tag with newline",
			input:    []byte("<tag>\n</tag>"),
			expected: []byte(`<tag/>`),
		},
		{
			name:     "tag with namespace",
			input:    []byte(`<ns:tag></ns:tag>`),
			expected: []byte(`<ns:tag/>`),
		},
		{
			name:     "tag with namespace and attributes",
			input:    []byte(`<ns:tag attr="value"></ns:tag>`),
			expected: []byte(`<ns:tag attr="value"/>`),
		},
		{
			name:     "tag with dots in name",
			input:    []byte(`<tag.name></tag.name>`),
			expected: []byte(`<tag.name/>`),
		},
		{
			name:     "tag with dashes in name",
			input:    []byte(`<tag-name></tag-name>`),
			expected: []byte(`<tag-name/>`),
		},
		{
			name:     "nested empty tags",
			input:    []byte(`<outer><inner></inner></outer>`),
			expected: []byte(`<outer><inner/></outer>`),
		},
		{
			name:     "multiple empty tags",
			input:    []byte(`<tag1></tag1><tag2></tag2>`),
			expected: []byte(`<tag1/><tag2/>`),
		},
		{
			name:     "real Salesforce example - description",
			input:    []byte(`<description></description>`),
			expected: []byte(`<description/>`),
		},
		{
			name:     "real Salesforce example - masterLabel",
			input:    []byte(`<masterLabel></masterLabel>`),
			expected: []byte(`<masterLabel/>`),
		},
		{
			name:     "real Salesforce example - groupingSortProperties",
			input:    []byte(`<groupingSortProperties></groupingSortProperties>`),
			expected: []byte(`<groupingSortProperties/>`),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := SelfClosing(test.input)
			if string(result) != string(test.expected) {
				t.Errorf("Input: %s\nExpected: %s\nGot: %s", test.input, test.expected, result)
			}
		})
	}
}

func TestSelfClosingWithAttributes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
	}{
		{
			name:     "empty tag stays open",
			input:    []byte(`<value></value>`),
			expected: []byte(`<value></value>`),
		},
		{
			name:     "empty tag with attributes",
			input:    []byte(`<blockId xsi:nil="true"></blockId>`),
			expected: []byte(`<blockId xsi:nil="true"/>`),
		},
		{
			name:     "non-empty tag with attributes should not change",
			input:    []byte(`<value xsi:type="xsd:string">x</value>`),
			expected: []byte(`<value xsi:type="xsd:string">x</value>`),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := SelfClosingWithAttributes(test.input)
			if string(result) != string(test.expected) {
				t.Errorf("Input: %s\nExpected: %s\nGot: %s", test.input, test.expected, result)
			}
		})
	}
}

func TestMarshalEmptyRoot(t *testing.T) {
	type matchingRules struct {
		XMLName struct{} `xml:"MatchingRules"`
		Xmlns   string   `xml:"xmlns,attr"`
		Rules   []string `xml:"matchingRules"`
	}
	out, err := Marshal(matchingRules{Xmlns: "http://soap.sforce.com/2006/04/metadata"})
	if err != nil {
		t.Fatal(err)
	}
	expected := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<MatchingRules xmlns=\"http://soap.sforce.com/2006/04/metadata\"/>\n\n"
	if string(out) != expected {
		t.Errorf("Expected: %q\nGot: %q", expected, out)
	}

	out, err = Marshal(matchingRules{Xmlns: "http://soap.sforce.com/2006/04/metadata", Rules: []string{"Rule"}})
	if err != nil {
		t.Fatal(err)
	}
	expected = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<MatchingRules xmlns=\"http://soap.sforce.com/2006/04/metadata\">\n    <matchingRules>Rule</matchingRules>\n</MatchingRules>\n"
	if string(out) != expected {
		t.Errorf("Expected: %q\nGot: %q", expected, out)
	}
}

func TestSelfClosingNamed(t *testing.T) {
	input := []byte("<value>\n    </value><stringValue></stringValue><values></values>")
	expected := "<value/><stringValue></stringValue><values></values>"
	if got := string(SelfClosingNamed(input, []string{"value"})); got != expected {
		t.Errorf("Expected: %s\nGot: %s", expected, got)
	}
	if got := string(SelfClosingNamed(input, nil)); got != string(input) {
		t.Errorf("Expected no change with no names, got: %s", got)
	}
}

func TestMarshalWritesNewlinesAndTabsLiterally(t *testing.T) {
	type field struct {
		XMLName  struct{} `xml:"CustomField"`
		HelpText string   `xml:"inlineHelpText"`
	}
	out, err := Marshal(field{HelpText: "First line\n\tSecond line"})
	if err != nil {
		t.Fatal(err)
	}
	expected := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<CustomField>\n    <inlineHelpText>First line\n\tSecond line</inlineHelpText>\n</CustomField>\n"
	if string(out) != expected {
		t.Errorf("Expected: %q\nGot: %q", expected, out)
	}
}

func TestWriteToFileLeavesFileUnchangedOnMarshalError(t *testing.T) {
	type unsupported struct {
		XMLName struct{}          `xml:"CustomObject"`
		Values  map[string]string `xml:"values"`
	}
	fileName := filepath.Join(t.TempDir(), "Account.object-meta.xml")
	original := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<CustomObject/>\n"
	if err := os.WriteFile(fileName, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if err := WriteToFile(unsupported{Values: map[string]string{"a": "b"}}, fileName); err == nil {
		t.Fatal("Expected a marshalling error")
	}
	got, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("Expected file to be unchanged: %q\nGot: %q", original, got)
	}
}

func TestWriteToFileLeavesStdoutOpen(t *testing.T) {
	type matchingRules struct {
		XMLName struct{} `xml:"MatchingRules"`
	}
	stdout := os.Stdout
	defer func() { os.Stdout = stdout }()
	f, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	os.Stdout = f
	if err := WriteToFile(matchingRules{}, "-"); err != nil {
		t.Fatal(err)
	}
	if err := WriteToFile(matchingRules{}, "-"); err != nil {
		t.Fatalf("Expected stdout to remain open after writing: %v", err)
	}
}

type writeTestRules struct {
	XMLName struct{} `xml:"MatchingRules"`
	Rules   []string `xml:"matchingRules"`
}

const writeTestRulesXML = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<MatchingRules>\n    <matchingRules>Rule</matchingRules>\n</MatchingRules>\n"

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestWriteToFileReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	fileName := filepath.Join(dir, "Account.matchingRule-meta.xml")
	if err := os.WriteFile(fileName, []byte("old contents that are longer than the new contents\n"+writeTestRulesXML), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(fileName, 0640); err != nil {
		t.Fatal(err)
	}
	if err := WriteToFile(writeTestRules{Rules: []string{"Rule"}}, fileName); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != writeTestRulesXML {
		t.Errorf("Expected: %q\nGot: %q", writeTestRulesXML, got)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(fileName)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0640 {
			t.Errorf("Expected mode 0640, got %o", info.Mode().Perm())
		}
	}
	if names := dirEntries(t, dir); len(names) != 1 {
		t.Errorf("Expected only the metadata file in %s, got %v", dir, names)
	}
}

func TestWriteToFileCreatesNewFile(t *testing.T) {
	dir := t.TempDir()
	fileName := filepath.Join(dir, "Account.matchingRule-meta.xml")
	if err := WriteToFile(writeTestRules{Rules: []string{"Rule"}}, fileName); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != writeTestRulesXML {
		t.Errorf("Expected: %q\nGot: %q", writeTestRulesXML, got)
	}
	if names := dirEntries(t, dir); len(names) != 1 {
		t.Errorf("Expected only the metadata file in %s, got %v", dir, names)
	}
}

func TestWriteToFileWritesThroughSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks requires privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.xml")
	if err := os.WriteFile(target, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "Account.matchingRule-meta.xml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := WriteToFile(writeTestRules{Rules: []string{"Rule"}}, link); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("Expected %s to remain a symlink", link)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != writeTestRulesXML {
		t.Errorf("Expected: %q\nGot: %q", writeTestRulesXML, got)
	}
}

func TestWriteToFileRemovesTemporaryFileWhenRenameFails(t *testing.T) {
	dir := t.TempDir()
	// A non-empty directory at the destination makes the rename fail.
	fileName := filepath.Join(dir, "Account.matchingRule-meta.xml")
	if err := os.MkdirAll(filepath.Join(fileName, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := WriteToFile(writeTestRules{Rules: []string{"Rule"}}, fileName); err == nil {
		t.Fatal("Expected an error replacing a directory")
	}
	if names := dirEntries(t, dir); len(names) != 1 {
		t.Errorf("Expected only the directory in %s, got %v", dir, names)
	}
}
