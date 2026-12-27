// Package markup percorre o HTML das páginas do Jantit.
package markup

import (
	"strings"

	"golang.org/x/net/html"
)

func Attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func Walk(n *html.Node, visit func(*html.Node)) {
	visit(n)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		Walk(child, visit)
	}
}

func Text(n *html.Node) string {
	var out strings.Builder
	Walk(n, func(child *html.Node) {
		if child.Type == html.TextNode {
			out.WriteString(child.Data)
			out.WriteByte(' ')
		}
	})
	return strings.Join(strings.Fields(out.String()), " ")
}
