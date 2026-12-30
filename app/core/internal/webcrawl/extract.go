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

// candidateTags là các thẻ có thể là vùng nội dung chính — ứng viên cho pickContentRoot (K-09).
// Không gồm "body" (K3-02): body luôn là superset của mọi candidate khác, nên với công thức điểm
// nhẹ hơn (1x link) nó dễ hoà/thắng candidate con cụ thể chỉ vì cộng dồn thêm nội dung không liên
// quan (vd quảng cáo) — "body" chỉ dùng làm fallback cuối cùng khi không có candidate nào điểm
// dương, xem nhánh fallback trong pickContentRoot.
var candidateTags = map[string]bool{"article": true, "main": true, "div": true, "section": true}

// contentScoreText duyệt đệ quy subtree của n (bỏ qua skippedTags), trả về tổng độ dài text của
// các thẻ mang nội dung thật (p/li/h1-h6) và tổng độ dài text nằm trong thẻ a (K-09) — dùng để
// chấm điểm candidate: textLen - linkLen (K3-02, trước là 2*linkLen — quá nặng, khiến nội dung
// chính của trang tutorial/doc có nhiều liên kết chéo hợp lệ (vd w3schools) bị vùi dưới một khối
// quảng cáo ngắn không link). Một khối toàn link (sidebar/nav dạng danh sách link, text nằm trọn
// trong <a>) có textLen == linkLen nên điểm bằng 0 — vẫn luôn thua nội dung thật có điểm dương.
func contentScoreText(n *html.Node) (textLen, linkLen int) {
	if n.Type == html.ElementNode {
		if skippedTags[n.Data] {
			return 0, 0
		}
		switch n.Data {
		case "p", "li", "h1", "h2", "h3", "h4", "h5", "h6":
			textLen += len(textOf(n))
		case "a":
			linkLen += len(textOf(n))
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		ct, cl := contentScoreText(c)
		textLen += ct
		linkLen += cl
	}
	return textLen, linkLen
}

// collectCandidates gom mọi node mang tag trong candidateTags, bỏ qua hẳn subtree skippedTags.
func collectCandidates(n *html.Node, out *[]*html.Node) {
	if n.Type == html.ElementNode {
		if skippedTags[n.Data] {
			return
		}
		if candidateTags[n.Data] {
			*out = append(*out, n)
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		collectCandidates(c, out)
	}
}

// pickContentRoot chọn vùng nội dung chính theo điểm mật độ nội dung (K-09) — thay cho cách tìm
// cứng thẻ đầu tiên khớp main/article/body trước đây, không bị đánh lừa bởi sidebar/nav có tag
// giống article/main nhưng toàn link ngắn.
func pickContentRoot(doc *html.Node) *html.Node {
	var candidates []*html.Node
	collectCandidates(doc, &candidates)

	var best *html.Node
	bestScore := 0
	for _, c := range candidates {
		textLen, linkLen := contentScoreText(c)
		score := textLen - linkLen
		if best == nil || score > bestScore {
			best = c
			bestScore = score
		}
	}
	if best == nil || bestScore <= 0 {
		if body := findFirst(doc, "body"); body != nil {
			return body
		}
		return doc
	}
	return best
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

	root := pickContentRoot(doc)

	var blocks []string
	extractBlocks(root, &blocks)
	return title, strings.Join(blocks, "\n\n"), nil
}
