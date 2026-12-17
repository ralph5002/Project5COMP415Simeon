package database

import "testing"

// TestClassifyRemoteWork checks that the main remote-work categories stay consistent.
func TestClassifyRemoteWork(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"Software Developers", "High"},
		{"Computer User Support Specialists", "Low"},
		{"Computer Network Architects", "Medium"},
	}

	for _, test := range tests {
		got, _ := classifyRemoteWork(test.title)
		if got != test.want {
			t.Errorf("classifyRemoteWork(%q) = %q, want %q", test.title, got, test.want)
		}
	}
}
