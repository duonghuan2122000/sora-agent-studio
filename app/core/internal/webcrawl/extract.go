package webcrawl

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

// findFirst tìm node đầu tiên (duyệt theo thứ tự tài liệu) có tag khớp.
func findFirst(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findFirst(c, tag); found != nil {
			return found
		}
	}
	return nil
}

// textOf ghép toàn bộ text node con của n thành 1 chuỗi, gọn khoảng trắng.
func textOf(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(sb.String()), " ")
}

// skippedTags là các thẻ bị loại bỏ hoàn toàn (không đệ quy vào con) — script/style là mã nguồn,
// nav/footer là điều hướng/chân trang, không phải nội dung chính.
var skippedTags = map[string]bool{"script": true, "style": true, "nav": true, "footer": true}

var headingLevel = map[string]string{"h1": "#", "h2": "##", "h3": "###", "h4": "####", "h5": "#####", "h6": "######"}

func extractBlocks(n *html.Node, blocks *[]string) {
	if n.Type == html.ElementNode {
		if skippedTags[n.Data] {
			return
		}
		if prefix, ok := headingLevel[n.Data]; ok {
			if text := textOf(n); text != "" {
				*blocks = append(*blocks, prefix+" "+text)
			}
			return
		}
		switch n.Data {
		case "p":
			if text := textOf(n); text != "" {
				*blocks = append(*blocks, text)
			}
			return
		case "ul", "ol":
			var items []string
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && c.Data == "li" {
					if text := textOf(c); text != "" {
						items = append(items, "- "+text)
					}
				}
			}
			if len(items) > 0 {
				*blocks = append(*blocks, strings.Join(items, "\n"))
			}
			return
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractBlocks(c, blocks)
	}
}

// ExtractMarkdown trích tiêu đề + nội dung chính từ HTML thô, bỏ script/style/nav/footer,
// trả về Markdown cơ bản (heading/đoạn văn/danh sách).
func ExtractMarkdown(htmlSrc string) (title string, markdown string, err error) {
	doc, err := html.Parse(strings.NewReader(htmlSrc))
	if err != nil {
		return "", "", fmt.Errorf("webcrawl: parse HTML thất bại: %w", err)
	}

	if titleNode := findFirst(doc, "title"); titleNode != nil {
		title = textOf(titleNode)
	}

	root := doc
	if main := findFirst(doc, "main"); main != nil {
		root = main
	} else if article := findFirst(doc, "article"); article != nil {
		root = article
	} else if body := findFirst(doc, "body"); body != nil {
		root = body
	}

	var blocks []string
	extractBlocks(root, &blocks)
	return title, strings.Join(blocks, "\n\n"), nil
}
