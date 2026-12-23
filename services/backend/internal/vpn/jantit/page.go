package jantit

import (
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func walk(n *html.Node, visit func(*html.Node)) {
	visit(n)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}
func text(n *html.Node) string {
	var out strings.Builder
	walk(n, func(child *html.Node) {
		if child.Type == html.TextNode {
			out.WriteString(child.Data)
			out.WriteByte(' ')
		}
	})
	return strings.Join(strings.Fields(out.String()), " ")
}

func parseChallenge(page, target, server string) (Challenge, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return Challenge{}, fmt.Errorf("formulário do Jantit inválido")
	}
	ch := Challenge{URL: target, fields: url.Values{}}
	base, _ := url.Parse(target)
	walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "form" {
			action, err := base.Parse(attr(n, "action"))
			if err != nil || action.Scheme != "https" || action.Host != base.Host || action.Path != base.Path || action.Query().Get("server") != server || action.Query().Get("type") != "OpenVPN" {
				return
			}
			walk(n, func(field *html.Node) {
				if field.Type != html.ElementNode {
					return
				}
				if attr(field, "data-sitekey") != "" {
					ch.SiteKey = attr(field, "data-sitekey")
				}
				if field.Data == "input" && attr(field, "type") == "hidden" && attr(field, "name") != "" {
					ch.fields.Set(attr(field, "name"), attr(field, "value"))
				}
			})
		}
		if n.Data == "a" {
			link, err := base.Parse(attr(n, "href"))
			if err == nil && link.Scheme == "https" && link.Host == base.Host && link.Path == "/download-openvpn.php" && link.Query().Get("server") == server {
				ch.download = link.String()
			}
		}
	})
	if ch.SiteKey == "" || len(ch.SiteKey) > 100 || ch.download == "" {
		return Challenge{}, fmt.Errorf("servidor indisponível ou formulário do Jantit alterado")
	}
	return ch, nil
}
