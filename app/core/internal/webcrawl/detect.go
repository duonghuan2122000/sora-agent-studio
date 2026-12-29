// Package webcrawl chứa logic crawl nội dung trang web khi câu hỏi người dùng chứa URL (làn K).
package webcrawl

import "regexp"

var urlRe = regexp.MustCompile(`https?://[^\s<>"']+`)

// trimTrailing bỏ dấu câu/ký tự bao quanh thường dính vào cuối URL khi người dùng gõ trong câu
// (dấu chấm hết câu, phẩy, ngoặc đơn/kép, ngoặc vuông).
func trimTrailing(s string) string {
	const trailing = ".,;:!?)]}'\""
	for len(s) > 0 && indexByte(trailing, s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	return s
}

func indexByte(set string, b byte) bool {
	for i := 0; i < len(set); i++ {
		if set[i] == b {
			return true
		}
	}
	return false
}

// ExtractURL tìm URL http(s) hợp lệ đầu tiên trong text. Trả về ("", false) nếu không có.
func ExtractURL(text string) (string, bool) {
	match := urlRe.FindString(text)
	if match == "" {
		return "", false
	}
	match = trimTrailing(match)
	if match == "" {
		return "", false
	}
	return match, true
}
