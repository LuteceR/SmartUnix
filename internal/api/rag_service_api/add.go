package rag_service_api

import (
	"bytes"
	"io"
	"log"
	"os"

	pb "github.com/LuteceR/SmartUnix/internal/pb/rag"
	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxPdfSize = 30 << 20 // 30 mb
const defaultChunkSize = 1000

func logError(err error) error {
	if err != nil {
		log.Print(err)
	}
	return err
}

func (s *RagServiceAPI) Add(stream pb.RAGAssistanService_AddServer) (retErr error) {
	req, err := stream.Recv()
	if err != nil {
		return logError(status.Errorf(codes.Unknown, "cannot receive pdf file"))
	}
	metadata := req.GetMetadata()

	if metadata == nil {
		return status.Error(codes.InvalidArgument, "first message must contain metadata")
	}

	log.Printf("receive an upload-document request for book %s by %s", metadata.Title, metadata.Author)

	file, err := os.CreateTemp("", "smartunix-*.pdf")
	if err != nil {
		return logError(status.Errorf(codes.Unknown, "connect create pdf file: %v", err))
	}
	pdfPath := file.Name()
	defer file.Close()
	defer func() {
		if err := os.Remove(pdfPath); err != nil && !os.IsNotExist(err) && retErr == nil {
			retErr = status.Errorf(codes.Unknown, "cannot remove the file: %v", err)
		}
	}()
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
			return logError(status.Error(codes.Unknown, "cannot write chunk - file size exceeded"))
		}
		_, err = pdfData.Write(chunk)
		if err != nil {
			return logError(status.Errorf(codes.Unknown, "cannot write bytes to buffer, %v", err))
		}

	}

	if _, err = file.Write(pdfData.Bytes()); err != nil {
		return logError(status.Errorf(codes.Unknown, "cannot write pdf file: %v", err))
	}

	if err := file.Close(); err != nil {
		return logError(status.Errorf(codes.Unknown, "cannot close the file: %v", err))
	}

	content, err := ragservice.ReadPDF(pdfPath)
	if err != nil {
		return logError(status.Errorf(codes.Internal, "cannot read pdf file: %v", err))
	}

	err = s.ragService.Add(
		stream.Context(),
		metadata.DocumentId,
		content,
		defaultChunkSize,
		ragservice.PayloadBook{
			DocumentID: metadata.DocumentId,
			BookName:   metadata.Title,
			Author:     metadata.Author,
		},
	)
	if err != nil {
		return logError(status.Errorf(codes.Internal, "cannot vectorize and save pdf: %v", err))
	}

	return stream.SendAndClose(&pb.AddResponse{
		DocumentId: metadata.DocumentId,
		Completed:  true,
		Message:    "PDF uploaded and indexed",
	})
}
