package main

import (
	"bufio"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strings"

	"ffdc_chatbot/pkg/database"
	"ffdc_chatbot/pkg/document"
	"ffdc_chatbot/pkg/embeddings"
	"ffdc_chatbot/pkg/rag"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := database.InitDB(os.Getenv("DBPATH"))
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()

	populated, err := database.IsDBPopulated(db)
	if err != nil {
		log.Fatalf("Error checking if DB is populated: %v", err)
	}

	if !populated {
		fmt.Println("Populating vector store from PDF...")
		if err := document.ProcessPDFByPage(os.Getenv("PDFPATH"), db); err != nil {
			log.Fatalf("Error processing PDF: %v", err)
		}
		fmt.Println("Vector store populated successfully.")
	}

	fmt.Println("Loading vector store from database...")
	vectorStore, err := database.LoadEmbeddings(db)
	if err != nil {
		log.Fatalf("Error loading embeddings from database: %v", err)
	}
	fmt.Printf("Loaded %d embeddings from the database.\n", len(vectorStore))

	fmt.Println("\n--- RAG System Ready ---")
	fmt.Println("Enter your query below. Type 'exit' to quit.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nQuery: ")
		if !scanner.Scan() {
			break
		}
		query := scanner.Text()
		if strings.ToLower(query) == "exit" {
			break
		}

		queryEmbedding, err := embeddings.GetEmbeddings(os.Getenv("EMBEDDINGMODEL"), query)
		if err != nil {
			log.Printf("Error generating query embedding: %v", err)
			continue
		}

		similarChunks := rag.FindSimilarChunks(queryEmbedding, vectorStore, 3)
		if len(similarChunks) == 0 {
			fmt.Println("No relevant information found in the document.")
			continue
		}

		context := strings.Join(similarChunks, "\n\n")
		fmt.Println("--- Retrieved Context ---" + context + "------------------------")

		prompt := fmt.Sprintf("Based on the following context, answer the user's query.\n\nContext:\n%s\n\nQuery: %s", context, query)

		fmt.Println("Generating response...")
		_, err = rag.GenerateResponse(os.Getenv("CHATMODEL"), prompt)
		if err != nil {
			log.Printf("Error generating response from chat model: %v", err)
		}
	}
}
