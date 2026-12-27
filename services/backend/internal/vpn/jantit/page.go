package jantit

import (
	"fmt"
	"net/url"
	"strings"

	"bindnet/backend/internal/vpn/jantit/markup"

	"golang.org/x/net/html"
)

func parseChallenge(page, target, server string) (Challenge, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return Challenge{}, fmt.Errorf("formulário do Jantit inválido")
	}
	ch := Challenge{URL: target, fields: url.Values{}}
	base, _ := url.Parse(target)
	markup.Walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "form" {
			action, err := base.Parse(markup.Attr(n, "action"))
			if err != nil || action.Scheme != "https" || action.Host != base.Host || action.Path != base.Path || action.Query().Get("server") != server || action.Query().Get("type") != "OpenVPN" {
				return
			}
			markup.Walk(n, func(field *html.Node) {
				if field.Type != html.ElementNode {
					return
				}
				if markup.Attr(field, "data-sitekey") != "" {
					ch.SiteKey = markup.Attr(field, "data-sitekey")
				}
				if field.Data == "input" && markup.Attr(field, "type") == "hidden" && markup.Attr(field, "name") != "" {
					ch.fields.Set(markup.Attr(field, "name"), markup.Attr(field, "value"))
				}
			})
		}
		if n.Data == "a" {
			link, err := base.Parse(markup.Attr(n, "href"))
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
