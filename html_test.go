package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetHeadingFromHTML(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "h1",
			input: `
				<html>
					<body>
						<h1>Welcome!</h1>
					</body>
				</html>
			`,
			want: "Welcome!",
		},
		{
			name: "h1 nested deeper",
			input: `
				<html>
					<body>
						<div>
							<h1>Welcome!</h1>
						</div>
					</body>
				</html>
			`,
			want: "Welcome!",
		},
		{
			name:  "h1 without html and body",
			input: `<h1>Welcome!</h1>`,
			want:  "Welcome!",
		},
		{
			name: "h2",
			input: `
				<html>
					<body>
						<h2>Welcome, but smaller!</h2>
					</body>
				</html>
			`,
			want: "Welcome, but smaller!",
		},
		{
			name: "h3",
			input: `
				<html>
					<body>
						<h3>Welcome, but even smaller!</h3>
					</body>
				</html>
			`,
			want: "",
		},
		{
			name: "no headings",
			input: `
				<html>
					<body>
						<p>Welcome, but smaller!</p>
					</body>
				</html>
			`,
			want: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := getHeadingFromHTML(tc.input)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "basic p",
			input: `
				<html>
					<body>
						<h1>Welcome!</h1>
						<p>This is the first paragraph</p>
					</body>
				</html>
			`,
			want: "This is the first paragraph",
		},
		{
			name:  "p without html and body",
			input: `<p>A lonely paragraph</p>`,
			want:  "A lonely paragraph",
		},
		{
			name: "p inside main",
			input: `
				<html>
					<body>
						<h1>Welcome!</h1>
						<p>This is the very first paragraph</p>

						<main>
							<p>But this is the one I really want</p>
						</main>
					</body>
				</html>
			`,
			want: "But this is the one I really want",
		},
		{
			name: "no p",
			input: `
				<html>
					<body>
						<h1>Welcome, but smaller!</h1>
					</body>
				</html>
			`,
			want: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := getFirstParagraphFromHTML(tc.input)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	testCases := []struct {
		name     string
		htmlBody string
		baseURL  string
		want     []string
	}{
		{
			name:    "absolute url",
			baseURL: "https://example.com",
			htmlBody: `
				<html>
					<body>
						<a href="https://example.com/blog/great-news">Link to a blog post</a>
					</body>
				</html>
			`,
			want: []string{"https://example.com/blog/great-news"},
		},
		{
			name:    "host-relative url",
			baseURL: "https://example.com/blog/great-news",
			htmlBody: `
				<html>
					<body>
						<a href="/root/news">Link to another post</a>
					</body>
				</html>
			`,
			want: []string{"https://example.com/root/news"},
		},
		{
			name:    "path-relative url",
			baseURL: "https://www.boot.dev/contact/us/",
			htmlBody: `
				<html>
					<body>
						<a href="email">Email</a>
					</body>
				</html>
			`,
			want: []string{"https://www.boot.dev/contact/us/email"},
		},
		{
			name:    "path-relative url without a trailing slash in a base url",
			baseURL: "https://www.boot.dev/contact/us/email",
			htmlBody: `
				<html>
					<body>
						<a href="twitter">Another related to a post</a>
					</body>
				</html>
			`,
			want: []string{"https://www.boot.dev/contact/us/twitter"},
		},
		{
			name:    "multiple urls",
			baseURL: "https://example.com/blog/",
			htmlBody: `
				<html>
					<body>
						<a href="great/news">Great news</a>
						<a href="even/greater/news">Even greater news</a>
					</body>
				</html>
			`,
			want: []string{
				"https://example.com/blog/great/news",
				"https://example.com/blog/even/greater/news",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var baseURL *url.URL
			if tc.baseURL != "" {
				var err error
				baseURL, err = url.Parse(tc.baseURL)
				if err != nil {
					t.Fatalf("couldn't parse a base URL: %v", err)
					return
				}
			}

			got, err := getURLsFromHTML(tc.htmlBody, baseURL)
			if err != nil {
				t.Errorf("got error: %v, want %v", err, tc.want)
				return
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	testCases := []struct {
		name     string
		htmlBody string
		baseURL  string
		want     []string
	}{
		{
			name:    "absolute url",
			baseURL: "https://example.com",
			htmlBody: `
				<html>
					<body>
						<img src="https://example.com/logo.svg">
					</body>
				</html>
			`,
			want: []string{"https://example.com/logo.svg"},
		},
		{
			name:    "host-relative url",
			baseURL: "https://example.com/blog/great-news",
			htmlBody: `
				<html>
					<body>
						<img src="/blog/images/mascot.png">
					</body>
				</html>
			`,
			want: []string{"https://example.com/blog/images/mascot.png"},
		},
		{
			name:    "path-relative url",
			baseURL: "https://www.boot.dev/contact/us/",
			htmlBody: `
				<html>
					<body>
						<img src="email.svg">
					</body>
				</html>
			`,
			want: []string{"https://www.boot.dev/contact/us/email.svg"},
		},
		{
			name:    "path-relative url without a trailing slash in a base url",
			baseURL: "https://www.boot.dev/contact/us/email",
			htmlBody: `
				<html>
					<body>
						<img src="twitter-logo.png">
					</body>
				</html>
			`,
			want: []string{"https://www.boot.dev/contact/us/twitter-logo.png"},
		},
		{
			name:    "multiple images",
			baseURL: "https://example.com/blog/",
			htmlBody: `
				<html>
					<body>
						<img src="great/news.svg">
						<img src="even/greater/news.jpg">
					</body>
				</html>
			`,
			want: []string{
				"https://example.com/blog/great/news.svg",
				"https://example.com/blog/even/greater/news.jpg",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var baseURL *url.URL
			if tc.baseURL != "" {
				var err error
				baseURL, err = url.Parse(tc.baseURL)
				if err != nil {
					t.Fatalf("couldn't parse a base URL: %v", err)
					return
				}
			}

			got, err := getImagesFromHTML(tc.htmlBody, baseURL)
			if err != nil {
				t.Errorf("got error: %v, want %v", err, tc.want)
				return
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	testCases := []struct {
		name     string
		htmlBody string
		pageURL  string
		want     PageData
	}{
		{
			name:    "absolute url",
			pageURL: "https://example.com",
			htmlBody: `
				<html>
					<body>
						<h1>Test Title</h1>
						<p>This is the first paragraph.</p>
						<a href="/link1">Link 1</a>
						<img src="/image1.jpg" alt="Image 1">
					</body>
				</html>
			`,
			want: PageData{
				URL:            "https://example.com",
				Heading:        "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://example.com/link1"},
				ImageURLs:      []string{"https://example.com/image1.jpg"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractPageData(tc.htmlBody, tc.pageURL)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
