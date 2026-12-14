package ragservice

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/ledongthuc/pdf"
	"github.com/pkg/errors"
	"google.golang.org/genai"
)

const DefaultOverlapSize = 50

type PayloadBook struct {
	DocumentID string
	BookName   string
	Author     string
	Text       string
}

type PayloadChunk struct {
	PageStart  int
	PageEnd    int
	ChunkIndex int
	ChunkSize  int
	Text       string
}

func ReadPDF(path string) (string, error) {
	f, r, err := pdf.Open(path)
	// remember close file
	if err != nil {
		return "", err
	}
	defer f.Close()
	var buf bytes.Buffer
	b, err := r.GetPlainText()
	if err != nil {
		return "", err
	}
	if _, err := buf.ReadFrom(b); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func chunkPointID(documentID string, chunkIndex int) string {
	name := fmt.Sprintf("%s:%d", documentID, chunkIndex)

	id := uuid.NewSHA1(uuid.NameSpaceURL, []byte(name))

	return id.String()
}

func (pb *PayloadBook) loadPdf(path string, bookName string, author string) error {
	content, err := ReadPDF(path)
	if err != nil {
		return errors.Wrapf(err, "Couldn't read pdf file: %s", path)
	}
	pb.BookName = bookName
	pb.Author = author
	pb.Text = content
	return nil
}

func ChunkText(content string, chunkSize int, overlapSize int) ([]PayloadChunk, error) {
	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("Content is empty")
	}
	if chunkSize <= 0 {
		return nil, fmt.Errorf("chunkSize must be greater than zero")
	}

	if overlapSize < 0 || overlapSize >= chunkSize {
		return nil, fmt.Errorf("overlapSize must be >= 0 and < chunkSize")
	}
	words := strings.Fields(content)
	chunks := make([]PayloadChunk, 0)
	step := chunkSize - overlapSize
	for start := 0; start < len(words); start += step {
		end := start + chunkSize
		if end > len(words) {
			end = len(words)
		}
		chunkText := strings.Join(words[start:end], " ")

		chunks = append(chunks, PayloadChunk{
			ChunkIndex: len(chunks),
			ChunkSize:  end - start,
			Text:       chunkText,
		})
		if end == len(words) {
			break
		}
	}
	return chunks, nil
}

func (rag *RAGService) Add(ctx context.Context, id string, content string, chunkSize int, payload PayloadBook) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("Document's id can't be empty")
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("Document's content can't be empty")
	}
	if chunkSize <= DefaultOverlapSize {
		return fmt.Errorf("chunksCount are equal to 0")
	}

	chunks, err := ChunkText(content, chunkSize, DefaultOverlapSize)
	if err != nil {
		return errors.Wrap(err, "Error occures while trying to chunk text")
	}
	for _, chunk := range chunks {
		result, err := rag.EmbeddingClient.Models.EmbedContent(
			ctx,
			rag.EmbeddingModel,
			genai.Text(chunk.Text),
			&genai.EmbedContentConfig{
				OutputDimensionality: &rag.EmbeddingDimension,
			},
		)
		if err != nil {
			return errors.Wrapf(err, "Couldn't create embedding for chunk, %d", chunk.ChunkIndex)
		}
		if result == nil || len(result.Embeddings) == 0 || result.Embeddings[0] == nil {
			return fmt.Errorf("embedding is nil for chunk %d", chunk.ChunkIndex)
		}
		vector := result.Embeddings[0].Values
		if len(vector) != int(rag.EmbeddingDimension) {
			return fmt.Errorf(
				"embedding dimension mismatch for chunk %d: expected %d, got %d",
				chunk.ChunkIndex,
				rag.EmbeddingDimension,
				len(vector),
			)
		}

		chunkPayload := map[string]any{
			"document_id": id,
			"book_name":   payload.BookName,
			"author":      payload.Author,
			"chunk_index": chunk.ChunkIndex,
			"chunk_size":  chunk.ChunkSize,
			"text":        chunk.Text,
		}

		pointID := chunkPointID(id, chunk.ChunkIndex)
		if err := rag.Storage.Upsert(
			ctx,
			pointID,
			vector,
			chunkPayload,
		); err != nil {
			return fmt.Errorf("Couldn't save document vector, %w", err)
		}

	}

	return nil
}
