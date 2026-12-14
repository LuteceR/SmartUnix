package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/LuteceR/SmartUnix/config"
	"github.com/LuteceR/SmartUnix/internal/bootstrap"
	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
	"github.com/ledongthuc/pdf"
)

const defaultChunkSize = 300

func readPDF(path string) (string, error) {
	file, reader, err := pdf.Open(path)
	if err != nil {
		return "", fmt.Errorf("open PDF %q: %w", path, err)
	}
	defer file.Close()

	textReader, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("extract text from PDF %q: %w", path, err)
	}

	var text bytes.Buffer
	if _, err := text.ReadFrom(textReader); err != nil {
		return "", fmt.Errorf("read extracted PDF text: %w", err)
	}
	return text.String(), nil
}

func main() {
	if len(os.Args) < 3 {
		log.Fatalf("usage: go run test.go <config.yaml> <book.pdf> [chunk-size]")
	}

	configPath := os.Args[1]
	pdfPath := os.Args[2]
	chunkSize := defaultChunkSize
	if len(os.Args) > 3 {
		var err error
		chunkSize, err = strconv.Atoi(os.Args[3])
		if err != nil {
			log.Fatalf("invalid chunk size %q: %v", os.Args[3], err)
		}
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	content, err := readPDF(pdfPath)
	if err != nil {
		log.Fatalf("read PDF: %v", err)
	}
	fmt.Printf("PDF text extracted: %d characters\n", len(content))

	chunks, err := ragservice.ChunkText(content, chunkSize, ragservice.DefaultOverlapSize)
	if err != nil {
		log.Fatalf("chunk PDF: %v", err)
	}
	fmt.Printf("PDF chunked: %d chunks\n", len(chunks))

	vectorStore := bootstrap.InitVectorStorage(
		cfg,
		cfg.Qdrant.Host,
		cfg.Qdrant.PortgRPC,
		cfg.Qdrant.Collection,
	)
	ragService := bootstrap.InitRAGService(cfg, vectorStore)

	documentID := "test-" + strconv.Itoa(os.Getpid())
	payload := ragservice.PayloadBook{
		DocumentID: documentID,
		BookName:   "Test PDF",
		Author:     "Test Author",
		Text:       content,
	}

	ctx := context.Background()
	if err := ragService.Add(ctx, documentID, content, chunkSize, payload); err != nil {
		log.Fatalf("add PDF to Qdrant: %v", err)
	}

	fmt.Printf("PDF added to Qdrant collection %q as document %q\n", cfg.Qdrant.Collection, documentID)
}
