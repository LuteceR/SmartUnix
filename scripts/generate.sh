!!!
THIS FILE WAS NOT UPDATED FOR A LOOONG WHILEE!!!!
DONT RUN IT
!!!

#!/usr/bin/env bash

set -e

cd "$(dirname "$0")/.."

echo "====================================="
echo "  SmartUnix Protobuf Code Generator"
echo "====================================="

command -v protoc >/dev/null 2>&1 || {
    echo "ERROR: protoc is not installed."
    exit 1
}

command -v protoc-gen-go >/dev/null 2>&1 || {
    echo "ERROR: protoc-gen-go not found."
    exit 1
}

command -v protoc-gen-go-grpc >/dev/null 2>&1 || {
    echo "ERROR: protoc-gen-go-grpc not found."
    exit 1
}

mkdir -p internal/pb

echo
echo "Generating SearchAssistant..."

protoc -I api \
    -I api/google \
    --go_out=internal/pb \
    --go_opt=paths=source_relative \
    --go-grpc_out=internal/pb \
    --go-grpc_opt=paths=source_relative \
    api/searchassistant/v1/searchassistant.proto

echo
echo "Generating UploadAssistant..."

protoc -I api \
    -I api/google \
    --go_out=internal/pb \
    --go_opt=paths=source_relative \
    --go-grpc_out=internal/pb \
    --go-grpc_opt=paths=source_relative \
    api/uploadassistant/v1/upload_assistant.proto

echo
echo "====================================="
echo "  Generation completed successfully!"
echo "====================================="
