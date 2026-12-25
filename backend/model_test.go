package main

import (
	"encoding/xml"
	"html"
	"testing"

	types "github.com/gordonpn/rss-feed-for-developers/fetcher/pkg"
	"github.com/gorilla/feeds"
)

func TestRSSItemDescriptionIsPlainText(t *testing.T) {
	const title = "Café <T> & Rust"
	const description = "Café 東京: learn <T> & Rust. What’s next?"
	const descriptionHTML = "Café 東京: learn &lt;T&gt; &amp; Rust. What’s next?"

	item := newFeedItem(types.Post{Title: title, Description: description, Link: "https://example.invalid/post"})
	feed := &feeds.Feed{
		Link:  &feeds.Link{Href: "https://example.invalid"},
		Items: []*feeds.Item{item},
	}
	rss := (&feeds.Rss{Feed: feed}).RssFeed()
	serialized, err := feeds.ToXML(rss)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Items []struct {
			Title       string `xml:"title"`
			Description string `xml:"description"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal([]byte(serialized), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Items) != 1 {
		t.Fatalf("decoded %d items, want 1", len(decoded.Items))
	}
	got := decoded.Items[0]
	if got.Title != title {
		t.Errorf("decoded title = %q, want %q", got.Title, title)
	}
	if got.Description != descriptionHTML {
		t.Errorf("decoded description = %q, want HTML text %q", got.Description, descriptionHTML)
	}
	if rendered := html.UnescapeString(got.Description); rendered != description {
		t.Errorf("rendered description = %q, want %q", rendered, description)
	}
}
