package document

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"ffdc_chatbot/pkg/database"
	"ffdc_chatbot/pkg/embeddings"
	"github.com/ledongthuc/pdf"
)

func GetPDFText(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	var textBuilder strings.Builder
	numPages := r.NumPage()

	for i := 1; i <= numPages; i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			log.Printf("WARN: Page %d is null in PDF: %s", i, path)
			continue
		}
		content, err := page.GetPlainText(nil)
		if err != nil {
			log.Printf("WARN: Error reading text from page %d in PDF %s: %v", i, path, err)
			continue
		}
		textBuilder.WriteString(content)
	}

	return textBuilder.String(), nil
}

func ProcessPDFByPage(path string, db *sql.DB) error {
	f, r, err := pdf.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	numPages := r.NumPage()
	for i := 1; i <= numPages; i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			log.Printf("WARN: Page %d is null in PDF: %s", i, path)
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			log.Printf("WARN: Error reading text from page %d in PDF %s: %v", i, path, err)
			continue
		}

		if len(strings.TrimSpace(text)) == 0 {
			continue
		}

		chunks := GetTextChunks(text, 2000, 100)
		for _, chunk := range chunks {
			embedding, err := embeddings.GetEmbeddings(os.Getenv("EMBEDDINGMODEL"), chunk)
			if err != nil {
				log.Printf("Error generating embedding for chunk from page %d: %v", i, err)
				continue
			}

			if err := database.StoreEmbedding(db, chunk, embedding); err != nil {
				log.Printf("Error storing embedding for chunk from page %d: %v", i, err)
			}
		}
		fmt.Printf("Embedded and saved chunks from page %d/%d\n", i, numPages)
	}

	return nil
}

func GetTextChunks(text string, chunkSize, chunkOverlap int) []string {
	if chunkSize <= 0 {
		return nil
	}

	var chunks []string
	start := 0
	for start < len(text) {
		end := start + chunkSize
		if end > len(text) {
			end = len(text)
		}

		chunks = append(chunks, text[start:end])
		start += chunkSize - chunkOverlap
	}

	return chunks
}
