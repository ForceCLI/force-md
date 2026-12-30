package internal

import "testing"

func TestTrimSuffixToEnd(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		suffix string
		want   string
	}{
		{"trims suffix at end", "Account.object", ".object", "Account"},
		{"trims suffix and what follows it", "Account.object-meta.xml", ".object", "Account"},
		{"trims at last occurrence", "My.object.Thing.object", ".object", "My.object.Thing"},
		{"returns input when suffix is absent", "test-account.xml", ".object", "test-account.xml"},
		{"returns empty string for empty input", "", ".object", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TrimSuffixToEnd(tt.s, tt.suffix); got != tt.want {
				t.Errorf("TrimSuffixToEnd(%q, %q) = %q, want %q", tt.s, tt.suffix, got, tt.want)
			}
		})
	}
}
