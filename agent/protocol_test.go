package main

import "testing"

func TestParsePathtreePath(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{
			`pathtree://?path=\\SERVER\Share\Folder`,
			`\\SERVER\Share\Folder`,
		},
		{
			`pathtree://?path=%5C%5CSERVER%5CShare%5CFolder`,
			`\\SERVER\Share\Folder`,
		},
		{
			`pathtree://?path=\\SERVER\Архитектура\Объект`,
			`\\SERVER\Архитектура\Объект`,
		},
	}

	for _, tc := range tests {
		got, err := parsePathtreePath(tc.in)
		if err != nil {
			t.Fatalf("parsePathtreePath(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("parsePathtreePath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParsePathtreePathMissing(t *testing.T) {
	_, err := parsePathtreePath(`pathtree://?other=1`)
	if err == nil {
		t.Fatal("expected error for missing path param")
	}
}
