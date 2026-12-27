package jantit

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"bindnet/backend/internal/vpn/jantit/markup"

	"golang.org/x/net/html"
)

type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var locationPattern = regexp.MustCompile(`^[a-z]+(?:-[a-z]+)*$`)

func (c *Client) Locations(ctx context.Context) ([]Option, error) {
	data, err := c.read(ctx, "GET", origin+"/free-openvpn", nil, 2<<20)
	if err != nil {
		return nil, err
	}
	return catalogLinks(string(data), false), nil
}

func (c *Client) Servers(ctx context.Context, location string) ([]Option, error) {
	if !locationPattern.MatchString(location) || len(location) > 60 {
		return nil, fmt.Errorf("localização inválida")
	}
	data, err := c.read(ctx, "GET", origin+"/free-openvpn-"+location, nil, 2<<20)
	if err != nil {
		return nil, err
	}
	return catalogLinks(string(data), true), nil
}

func catalogLinks(page string, servers bool) []Option {
	doc, _ := html.Parse(strings.NewReader(page))
	base, _ := url.Parse(origin)
	seen := map[string]bool{}
	out := []Option{}
	markup.Walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode || n.Data != "a" {
			return
		}
		link, err := base.Parse(markup.Attr(n, "href"))
		if err != nil || link.Host != base.Host || link.Scheme != "https" {
			return
		}
		var id, name string
		if servers {
			if link.Path != "/create-free-account" || link.Query().Get("type") != "OpenVPN" {
				return
			}
			id = link.Query().Get("server")
			if !serverPattern.MatchString(id) {
				return
			}
			name = id
		} else {
			id = strings.TrimPrefix(link.Path, "/free-openvpn-")
			if id == link.Path || !locationPattern.MatchString(id) {
				return
			}
			name = strings.ReplaceAll(id, "-", " ")
		}
		if !seen[id] && len(out) < 200 {
			out = append(out, Option{ID: id, Name: name})
			seen[id] = true
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
