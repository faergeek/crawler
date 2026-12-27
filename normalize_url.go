package main

import (
	"fmt"
	"net/url"
	"strings"
)

func normalizeURL(input string) (string, error) {
	u, err := url.Parse(strings.ToLower(input))
	if err != nil {
		return "", fmt.Errorf("invalid url: %w", err)
	}

	b := new(strings.Builder)

	fmt.Fprint(b, u.Host)

	for start, end := 0, 0; start < len(u.Path); end++ {
		if u.Path[start] == '/' {
			start++
			continue
		}

		if end == len(u.Path) || u.Path[end] == '/' {
			b.WriteByte('/')
			fmt.Fprint(b, u.Path[start:end])
			start = end + 1
		}
	}

	if u.RawQuery != "" {
		fmt.Fprintf(b, "?%s", u.RawQuery)
	}

	return b.String(), nil
}
