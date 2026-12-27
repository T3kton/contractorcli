package cmd

import (
	"slices"
	"testing"
)

func TestSplitArgs(t *testing.T) {
	for _, test := range []struct {
		name     string
		line     string
		expected []string
	}{
		{"empty", "", []string{}},
		{"only spaces", " \t ", []string{}},
		{"plain", "  blueprint  list ", []string{"blueprint", "list"}},
		{"double quotes", `blueprint update myblueprint -d "New Description"`, []string{"blueprint", "update", "myblueprint", "-d", "New Description"}},
		{"single quotes", `-d 'New "Description" \'`, []string{"-d", `New "Description" \`}},
		{"escaped space", `-d New\ Description`, []string{"-d", "New Description"}},
		{"quotes inside of an argument", `--description="New Description"`, []string{"--description=New Description"}},
		{"escapes in double quotes", `"a \"b\" \\ \n"`, []string{`a "b" \ \n`}},
		{"empty argument", `-d ""`, []string{"-d", ""}},
		{"quote not closed", `-d "New Description`, []string{"-d", "New Description"}},
		{"trailing backslash", `a\`, []string{`a\`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := splitArgs(test.line); !slices.Equal(got, test.expected) {
				t.Errorf("got %q, want %q", got, test.expected)
			}
		})
	}
}
