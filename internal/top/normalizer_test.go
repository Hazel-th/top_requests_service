package top

import "testing"

func TestNormalizeQuery(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "trims lowercases and collapses spaces", in: "  iPhone   15  ", want: "iphone 15"},
		{name: "collapses tabs and newlines", in: "\tGo\n  Books\t", want: "go books"},
		{name: "empty after trim", in: "   \t\n  ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeQuery(tt.in)
			if got != tt.want {
				t.Fatalf("NormalizeQuery(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
