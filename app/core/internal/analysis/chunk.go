// Package analysis cung cấp các hàm xử lý nội dung .md cho luồng phân tích/RAG (lộ trình A).
package analysis

import "strings"

// Chunk là một đoạn nội dung markdown đã được tách, kèm heading cha gần nhất
// để giữ ngữ cảnh khi dùng cho embedding/retrieval (A-03).
type Chunk struct {
	Index   int
	Heading string
	Content string
}

// ChunkMarkdown tách content markdown thành các Chunk theo heading (#..######).
// Mỗi chunk giữ heading cha gần nhất. Nếu nội dung dưới một heading dài hơn
// maxChunkSize ký tự, tách tiếp theo ranh giới đoạn (dòng trống) để không chunk
// nào vượt maxChunkSize. maxChunkSize <= 0 nghĩa là không giới hạn kích thước.
func ChunkMarkdown(content string, maxChunkSize int) []Chunk {
	sections := splitByHeading(content)

	var chunks []Chunk
	for _, s := range sections {
		for _, part := range splitBySize(s.body, maxChunkSize) {
			if strings.TrimSpace(part) == "" {
				continue
			}
			chunks = append(chunks, Chunk{
				Index:   len(chunks),
				Heading: s.heading,
				Content: strings.TrimSpace(part),
			})
		}
	}
	return chunks
}

type section struct {
	heading string
	body    string
}

// splitByHeading tách content thành các section, mỗi section bắt đầu từ một dòng
// heading markdown (hoặc không có heading nào, với nội dung trước heading đầu tiên).
func splitByHeading(content string) []section {
	lines := strings.Split(content, "\n")

	var sections []section
	currentHeading := ""
	var currentBody strings.Builder

	flush := func() {
		body := currentBody.String()
		if strings.TrimSpace(body) != "" {
			sections = append(sections, section{heading: currentHeading, body: body})
		}
		currentBody.Reset()
	}

	for _, line := range lines {
		if isHeadingLine(line) {
			flush()
			currentHeading = strings.TrimSpace(strings.TrimLeft(line, "#"))
			currentBody.WriteString(line)
			currentBody.WriteString("\n")
			continue
		}
		currentBody.WriteString(line)
		currentBody.WriteString("\n")
	}
	flush()

	return sections
}

func isHeadingLine(line string) bool {
	trimmed := strings.TrimLeft(line, " \t")
	i := 0
	for i < len(trimmed) && trimmed[i] == '#' {
		i++
	}
	if i == 0 || i > 6 {
		return false
	}
	return i == len(trimmed) || trimmed[i] == ' '
}

// splitBySize tách body thành các phần không vượt quá maxSize ký tự, cắt theo
// ranh giới đoạn (dòng trống) khi có thể. maxSize <= 0 nghĩa là không giới hạn.
func splitBySize(body string, maxSize int) []string {
	if maxSize <= 0 || len(body) <= maxSize {
		return []string{body}
	}

	paragraphs := strings.Split(body, "\n\n")

	var parts []string
	var current strings.Builder

	for _, p := range paragraphs {
		candidateLen := current.Len() + len(p) + 2
		if current.Len() > 0 && candidateLen > maxSize {
			parts = append(parts, current.String())
			current.Reset()
		}
		if current.Len() > 0 {
			current.WriteString("\n\n")
		}
		current.WriteString(p)

		// Đoạn đơn lẻ vẫn vượt maxSize: cắt cứng theo ký tự để đảm bảo giới hạn.
		for current.Len() > maxSize {
			s := current.String()
			parts = append(parts, s[:maxSize])
			current.Reset()
			current.WriteString(s[maxSize:])
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}
