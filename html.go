package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func extractPageData(html, pageURL string) (result PageData) {
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		return
	}

	result.URL = pageURL
	result.Heading = getHeadingFromHTML(html)
	result.FirstParagraph = getFirstParagraphFromHTML(html)

	result.OutgoingLinks, err = getURLsFromHTML(html, baseURL)
	if err != nil {
		return
	}

	result.ImageURLs, err = getImagesFromHTML(html, baseURL)
	if err != nil {
		return
	}

	return
}

func getHeadingFromHTML(input string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(input))
	if err != nil {
		return ""
	}

	text := doc.Find("h1").First().Text()
	if text == "" {
		text = doc.Find("h2").First().Text()
	}

	return text
}

func getFirstParagraphFromHTML(input string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(input))
	if err != nil {
		return ""
	}

	text := doc.Find("main p").First().Text()
	if text == "" {
		text = doc.Find("p").First().Text()
	}

	return text
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to parse html: %w", err)
	}

	anchors := doc.Find("a")
	urls := make([]string, 0, anchors.Length())
	anchors.Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}

		u, err := url.Parse(href)
		if err != nil {
			return
		}

		urls = append(urls, baseURL.ResolveReference(u).String())
	})

	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to parse html: %w", err)
	}

	imgs := doc.Find("img")
	srcs := make([]string, 0, imgs.Length())
	imgs.Each(func(_ int, s *goquery.Selection) {
		src, ok := s.Attr("src")
		if !ok {
			return
		}

		u, err := url.Parse(src)
		if err != nil {
			return
		}

		srcs = append(srcs, baseURL.ResolveReference(u).String())
	})

	return srcs, nil
}
