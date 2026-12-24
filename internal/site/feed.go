package site

import (
	"encoding/xml"
	"time"

	"github.com/rustatian/rustatian.me/internal/blog"
	"github.com/rustatian/rustatian.me/internal/profile"
)

type rssFeed struct {
	XMLName   xml.Name   `xml:"rss"`
	Version   string     `xml:"version,attr"`
	AtomNS    string     `xml:"xmlns:atom,attr"`
	Channel   rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string      `xml:"title"`
	Link          string      `xml:"link"`
	Description   string      `xml:"description"`
	Language      string      `xml:"language"`
	LastBuildDate string      `xml:"lastBuildDate"`
	AtomLink      rssAtomLink `xml:"atom:link"`
	Items         []rssItem   `xml:"item"`
}

type rssAtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description"`
	Categories  []string `xml:"category,omitempty"`
}

func buildRSS(posts []blog.Post, now time.Time) ([]byte, error) {
	lastBuild := now.UTC().Format(time.RFC1123Z)
	if len(posts) > 0 {
		lastBuild = posts[0].RFC2822Date
	}

	items := make([]rssItem, 0, len(posts))
	for _, p := range posts {
		var cats []string
		for _, t := range p.Tags {
			cats = append(cats, t.Label)
		}
		items = append(items, rssItem{
			Title:       p.Title,
			Link:        p.PageURL,
			GUID:        p.PageURL,
			PubDate:     p.RFC2822Date,
			Description: p.Summary,
			Categories:  cats,
		})
	}

	feed := rssFeed{
		Version: "2.0",
		AtomNS:  "http://www.w3.org/2005/Atom",
		Channel: rssChannel{
			Title:         profile.Profile.Name + " - Blog",
			Link:          profile.SiteURL + "/",
			Description:   blogDescription,
			Language:      "en",
			LastBuildDate: lastBuild,
			AtomLink: rssAtomLink{
				Href: profile.SiteURL + "/feed.xml",
				Rel:  "self",
				Type: "application/rss+xml",
			},
			Items: items,
		},
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(append([]byte(xml.Header), out...), '\n'), nil
}
