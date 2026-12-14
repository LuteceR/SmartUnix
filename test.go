package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	models "github.com/LuteceR/SmartUnix/internal/pb/models"
	rag "github.com/LuteceR/SmartUnix/internal/pb/rag"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	pdfPath := `C:\Users\lagge\Downloads\samilkina_n__informatika_injenernie_klassi_8_11_praktikum_1.pdf`

	// Your gRPC server listens on 50067 in the repository version.
	conn, err := grpc.NewClient(
		"localhost:50067",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := rag.NewRAGAssistanServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	stream, err := client.Add(ctx)
	if err != nil {
		log.Fatal("cannot open upload stream: ", err)
	}

	documentID := fmt.Sprintf("test-%d", time.Now().Unix())

	// First message: metadata.
	err = stream.Send(&rag.AddRequest{
		Data: &rag.AddRequest_Metadata{
			Metadata: &models.BookMetadata{
				DocumentId: documentID,
				Title:      "Test Book",
				Author:     "Test Author",
				Year:       2024,
				Grade:      10,
				Subject:    models.Subject_SUBJECT_MATHEMATICS,
			},
		},
	})
	if err != nil {
		log.Fatal("cannot send metadata: ", err)
	}

	// Read PDF.
	file, err := os.Open(pdfPath)
	if err != nil {
		log.Fatal("cannot open PDF: ", err)
	}
	defer file.Close()

	// Send PDF data in 1 MB chunks.
	buffer := make([]byte, 1<<20)
	var total int64

	for {
		n, readErr := file.Read(buffer)

		if n > 0 {
			err = stream.Send(&rag.AddRequest{
				Data: &rag.AddRequest_PdfChunk{
					PdfChunk: buffer[:n],
				},
			})
			if err != nil {
				log.Fatal("cannot send PDF chunk: ", err)
			}

			total += int64(n)
			log.Printf("Sent %d bytes", total)
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			log.Fatal("cannot read PDF: ", readErr)
		}
	}

	// Finish the stream and receive the response.
	response, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatal("upload failed: ", err)
	}

	log.Printf("Upload response: %+v", response)
}
