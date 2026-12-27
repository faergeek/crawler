package main

import (
	"strings"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		want          string
		wantErrPrefix string
	}{
		{
			name:  "remove scheme",
			input: "https://example.com/other/path",
			want:  "example.com/other/path",
		},
		{
			name:  "remove trailing slash",
			input: "https://example.com/trailing/slash/",
			want:  "example.com/trailing/slash",
		},
		{
			name:  "mixed case",
			input: "https://EXAMPLE.com/I-Am/The-Path",
			want:  "example.com/i-am/the-path",
		},
		{
			name:  "remove a trailing slash if there is no path",
			input: "https://example.com/",
			want:  "example.com",
		},
		{
			name:  "remove duplicate slashes",
			input: "https://example.com/lots///of///slashes",
			want:  "example.com/lots/of/slashes",
		},
		{
			name:  "query strings",
			input: "https://example.com?query=string&query=number&foo=bar",
			want:  "example.com?query=string&query=number&foo=bar",
		},
		{
			name:  "empty query is removed",
			input: "https://example.com?",
			want:  "example.com",
		},
		{
			name:  "path escapes",
			input: "https://example.com/foobar%2D%31%32%33",
			want:  "example.com/foobar-123",
		},
		{
			name:          "invalid url",
			input:         ":\\example.com",
			want:          "example.com/i-am/the-path",
			wantErrPrefix: "invalid url",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeURL(tc.input)
			if tc.wantErrPrefix != "" {
				if err == nil {
					t.Errorf("got %q, want err %q", got, tc.wantErrPrefix)
					return
				}

				if !strings.HasPrefix(err.Error(), tc.wantErrPrefix) {
					t.Errorf("got err %q, want err prefix %q", err, tc.wantErrPrefix)
					return
				}

				if got != "" {
					t.Errorf("got %q, want an empty string", got)
				}
				return
			}

			if err != nil {
				t.Errorf("got error: %v, want %q", err, tc.want)
				return
			}

			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
