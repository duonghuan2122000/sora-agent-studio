// Package analysis cung cấp các hàm xử lý nội dung .md cho luồng phân tích/RAG (lộ trình A).
package analysis

import "fmt"

// DefaultSmallFileTokenThreshold là ngưỡng token mặc định để coi một file .md
// là "nhỏ" (đẩy thẳng vào prompt) thay vì "lớn" (cần chunk/retrieval - A-03).
const DefaultSmallFileTokenThreshold = 4000

// EstimateTokens ước lượng số token của content theo kinh nghiệm phổ biến
// cho văn bản tiếng Việt/Anh: ~4 ký tự ≈ 1 token. Đây là ước lượng xấp xỉ,
// không gọi tokenizer thật (tránh phụ thuộc nặng ở bước đầu).
func EstimateTokens(content string) int {
	if content == "" {
		return 0
	}
	runeCount := len([]rune(content))
	tokens := runeCount / 4
	if runeCount%4 != 0 {
		tokens++
	}
	return tokens
}

// IsSmallFile trả về true nếu content ước lượng dưới ngưỡng threshold token.
// threshold <= 0 sẽ dùng DefaultSmallFileTokenThreshold.
func IsSmallFile(content string, threshold int) bool {
	if threshold <= 0 {
		threshold = DefaultSmallFileTokenThreshold
	}
	return EstimateTokens(content) < threshold
}

// BuildDirectPrompt ghép nội dung .md (đã có từ GetOrConvert - D-04) thẳng vào
// prompt cho LLM khi file nhỏ, kèm câu hỏi của người dùng. Dùng cho hạng mục A-01;
// việc gọi hàm này từ luồng hỏi đáp thật (App.SendMessage) thuộc A-05.
func BuildDirectPrompt(fileName, mdContent, question string) string {
	return fmt.Sprintf("Nội dung file %q:\n\n%s\n\nCâu hỏi: %s", fileName, mdContent, question)
}
