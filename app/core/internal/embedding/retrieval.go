package embedding

import (
	"encoding/json"
	"math"
	"sort"
)

// ScoredChunk là một chunk kèm điểm cosine similarity so với câu hỏi (A-04).
type ScoredChunk struct {
	ChunkID int64
	Heading string
	Content string
	Score   float64
}

// TopKChunks trả về tối đa k chunk của fileID có embedding gần queryVector nhất
// (cosine similarity), sắp xếp giảm dần theo Score. Chunk chưa có embedding, hoặc
// có vector hỏng (rỗng/khác độ dài), bị bỏ qua thay vì làm lỗi toàn bộ truy vấn.
func (r *Repository) TopKChunks(fileID int64, queryVector []float64, k int) ([]ScoredChunk, error) {
	if k <= 0 {
		return []ScoredChunk{}, nil
	}

	rows, err := r.db.Query(
		`SELECT c.id, c.heading, c.content, e.vector
		 FROM chunks c JOIN embeddings e ON e.chunk_id = c.id
		 WHERE c.file_id = ?`,
		fileID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	scored := make([]ScoredChunk, 0)
	for rows.Next() {
		var id int64
		var heading, content, vectorJSON string
		if err := rows.Scan(&id, &heading, &content, &vectorJSON); err != nil {
			return nil, err
		}
		var vector []float64
		if err := json.Unmarshal([]byte(vectorJSON), &vector); err != nil {
			continue
		}
		score, ok := cosineSimilarity(queryVector, vector)
		if !ok {
			continue
		}
		scored = append(scored, ScoredChunk{ChunkID: id, Heading: heading, Content: content, Score: score})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })
	if len(scored) > k {
		scored = scored[:k]
	}
	return scored, nil
}

// cosineSimilarity tính cosine similarity giữa a và b. Trả về ok=false nếu độ dài
// khác nhau hoặc một trong hai vector có norm = 0 (không so sánh được).
func cosineSimilarity(a, b []float64) (float64, bool) {
	if len(a) == 0 || len(a) != len(b) {
		return 0, false
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0, false
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), true
}
