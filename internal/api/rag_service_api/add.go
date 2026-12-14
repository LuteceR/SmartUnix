package rag_service_api

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"

	pb "github.com/LuteceR/SmartUnix/internal/pb/rag"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxPdfSize = 30 << 20 // 30 mb

func logError(err error) error {
	if err != nil {
		log.Print(err)
	}
	return err
}

func (s *RagServiceAPI) Add(stream pb.RAGAssistanService_AddServer) error {
	req, err := stream.Recv()
	if err != nil {
		return logError(status.Errorf(codes.Unknown, "cannot receive pdf file"))
	}

	log.Printf("receive an upload-document request for book %s by %s", req.GetMetadata().Title, req.GetMetadata().Author)

	pdfPath := fmt.Sprintf("tmp/%s.pdf", req.GetMetadata().DocumentId)
	file, err := os.Create(pdfPath)
	if err != nil {
		return logError(status.Errorf(codes.Unknown, "connect create pdf file: %v", err))
	}
	defer file.Close()
	pdfData := bytes.Buffer{}
	pdfSize := 0
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			log.Print("no more data to read")
			break
		}
		if err != nil {
			return logError(status.Errorf(codes.Unknown, "cannot receive chunk data: %v", err))
		}
		chunk := req.GetPdfChunk()
		pdfSize += len(chunk)
		if pdfSize > maxPdfSize {
			return logError(status.Errorf(codes.Unknown, "cannot write chunk - file size exceeded, %v", err))
		}
		_, err = pdfData.Write(chunk)
		if err != nil {
			return logError(status.Errorf(codes.Unknown, "cannot write bytes to buffer, %v", err))
		}
	}

	if _, err = file.Write(pdfData.Bytes()); err != nil {
		return logError(status.Errorf(codes.Unknown, "cannot write pdf file: %v", err))
	}

	return stream.SendAndClose(&pb.AddResponse{
		DocumentId: req.GetMetadata().DocumentId,
		Completed:  true,
		Message:    "PDF uploaded",
	})
}
