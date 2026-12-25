package main

import (
	"html"
	"time"

	types "github.com/gordonpn/rss-feed-for-developers/fetcher/pkg"
	. "github.com/gorilla/feeds" //nolint:golint
)

func (a *App) getFeed() (string, error) {
	now := time.Now()
	feed := &Feed{
		Title:       "Feed for Developers",
		Link:        &Link{Href: "https://rss.gordon-pn.com"},
		Description: "Top articles and posts from Dev.to and Reddit",
		Author:      &Author{Name: "gordonpn", Email: "rss@gordon-pn.com"},
		Created:     now,
	}

	feed.Items = []*Item{}

	query := `SELECT * FROM posts WHERE published > CURRENT_TIMESTAMP - INTERVAL '91 day'`
	rows, err := a.DB.Query(query)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	for rows.Next() {
		thisPost := types.Post{}
		if err = rows.Scan(
			&thisPost.Title,
			&thisPost.Link,
			&thisPost.Description,
			&thisPost.Published,
			&thisPost.Author,
			&thisPost.ID,
		); err != nil {
			return "", err
		}
		feed.Items = append(feed.Items, newFeedItem(thisPost))
	}
	rssFeed := (&Rss{Feed: feed}).RssFeed()
	rssFeed.Ttl = 720
	rss, err := ToXML(rssFeed)
	return rss, err
}

func newFeedItem(post types.Post) *Item {
	return &Item{
		Title:  post.Title,
		Link:   &Link{Href: post.Link},
		Author: &Author{Name: post.Author},
		// RSS readers can render descriptions as HTML. The serializer handles XML escaping.
		Description: html.EscapeString(post.Description),
		Id:          post.Link,
		Created:     post.Published,
	}
}
