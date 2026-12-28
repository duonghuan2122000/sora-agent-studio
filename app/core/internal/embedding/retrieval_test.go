package embedding

import (
	"database/sql"
	"encoding/json"
	"testing"
)

// insertTestChunkWithEmbedding chèn thẳng chunk + embedding giả cố định vào DB test,
// không gọi HTTP thật.
func insertTestChunkWithEmbedding(t *testing.T, db *sql.DB, fileID int64, index int, heading, content string, vector []float64) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO chunks (file_id, chunk_index, heading, content) VALUES (?, ?, ?, ?)`,
		fileID, index, heading, content,
	)
	if err != nil {
		t.Fatalf("insert chunk test: %v", err)
	}
	chunkID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("lastInsertId chunk: %v", err)
	}
	if vector != nil {
		encoded, err := json.Marshal(vector)
		if err != nil {
			t.Fatalf("encode vector test: %v", err)
		}
		if _, err := db.Exec(
			`INSERT INTO embeddings (chunk_id, model_id, vector) VALUES (?, 'test-model', ?)`,
			chunkID, string(encoded),
		); err != nil {
			t.Fatalf("insert embedding test: %v", err)
		}
	}
	return chunkID
}

func TestTopKChunksOrdersBySimilarityDescending(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)

	// query = [1,0]. similarity giảm dần: C_exact(1,0)=1 > C_close(1,0.1) > C_far(0,1)=0
	insertTestChunkWithEmbedding(t, repo.db, fileID, 0, "Far", "nội dung far", []float64{0, 1})
	insertTestChunkWithEmbedding(t, repo.db, fileID, 1, "Exact", "nội dung exact", []float64{1, 0})
	insertTestChunkWithEmbedding(t, repo.db, fileID, 2, "Close", "nội dung close", []float64{1, 0.1})

	got, err := repo.TopKChunks(fileID, []float64{1, 0}, 2)
	if err != nil {
		t.Fatalf("TopKChunks lỗi: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("muốn 2 kết quả (k=2), được %d", len(got))
	}
	if got[0].Heading != "Exact" || got[1].Heading != "Close" {
		t.Fatalf("thứ tự top-k sai: %+v", got)
	}
	if got[0].Score < got[1].Score {
		t.Fatalf("score không giảm dần: %+v", got)
	}
}

func TestTopKChunksSkipsChunkWithoutEmbedding(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)

	insertTestChunkWithEmbedding(t, repo.db, fileID, 0, "Có embedding", "nd", []float64{1, 0})
	insertTestChunkWithEmbedding(t, repo.db, fileID, 1, "Chưa embedding", "nd2", nil)

	got, err := repo.TopKChunks(fileID, []float64{1, 0}, 5)
	if err != nil {
		t.Fatalf("TopKChunks lỗi: %v", err)
	}
	if len(got) != 1 || got[0].Heading != "Có embedding" {
		t.Fatalf("muốn chỉ chunk có embedding, được %+v", got)
	}
}

func TestTopKChunksKGreaterThanAvailable(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)
	insertTestChunkWithEmbedding(t, repo.db, fileID, 0, "A", "nd", []float64{1, 0})

	got, err := repo.TopKChunks(fileID, []float64{1, 0}, 10)
	if err != nil {
		t.Fatalf("TopKChunks lỗi: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("muốn 1 kết quả, được %d", len(got))
	}
}

func TestTopKChunksKZeroOrNegativeReturnsEmpty(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)
	insertTestChunkWithEmbedding(t, repo.db, fileID, 0, "A", "nd", []float64{1, 0})

	for _, k := range []int{0, -1} {
		got, err := repo.TopKChunks(fileID, []float64{1, 0}, k)
		if err != nil {
			t.Fatalf("TopKChunks lỗi với k=%d: %v", k, err)
		}
		if len(got) != 0 {
			t.Fatalf("k=%d muốn rỗng, được %+v", k, got)
		}
	}
}
