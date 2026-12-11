package ragservice

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"github.com/pkg/errors"
)

func (rag *RAGService) AddDocument(ctx context.Context, id string, content string, payload map[string]any) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("Document's id can't be empty")
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("Document's content can't be empty")
	}
	result, err := rag.embeddingModel.EmbedContent(
		ctx,
		genai.Text(content),
	)
	if err != nil {
		return errors.Wrap(err, "Couldn't create embedding")
	}
	if result == nil || result.Embedding == nil {
		return fmt.Errorf("embedding is nil")
	}
	if err := rag.Storage.Upsert(ctx, id, result.Embedding.Values, payload); err != nil {
		return fmt.Errorf("Couldn't save document vector, %w", err)
	}
	return nil
}
