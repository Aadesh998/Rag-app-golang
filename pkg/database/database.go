package database

import (
	"database/sql"
	"encoding/json"
	"log"

	_ "modernc.org/sqlite"
)

type Embedding struct {
	ID        int
	Chunk     string
	Embedding []float64
}

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS embeddings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			chunk TEXT NOT NULL,
			embedding TEXT NOT NULL
		)
	`)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func IsDBPopulated(db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM embeddings").Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func StoreEmbedding(db *sql.DB, chunk string, embedding []float64) error {
	embeddingJSON, err := json.Marshal(embedding)
	if err != nil {
		return err
	}

	_, err = db.Exec("INSERT INTO embeddings (chunk, embedding) VALUES (?, ?)", chunk, string(embeddingJSON))
	return err
}

func LoadEmbeddings(db *sql.DB) ([]Embedding, error) {
	rows, err := db.Query("SELECT id, chunk, embedding FROM embeddings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var embeddings []Embedding
	for rows.Next() {
		var emb Embedding
		var embeddingJSON string
		if err := rows.Scan(&emb.ID, &emb.Chunk, &embeddingJSON); err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}

		if err := json.Unmarshal([]byte(embeddingJSON), &emb.Embedding); err != nil {
			log.Printf("Error unmarshaling embedding: %v", err)
			continue
		}
		embeddings = append(embeddings, emb)
	}

	return embeddings, nil
}
