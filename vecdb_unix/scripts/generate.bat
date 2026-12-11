
@echo off
setlocal

cd /d "%~dp0.."

echo =====================================
echo   SmartUnix Protobuf Code Generator
echo =====================================

where protoc >nul 2>nul
if errorlevel 1 (
    echo ERROR: protoc is not installed or not in PATH.
    exit /b 1
)

where protoc-gen-go >nul 2>nul
if errorlevel 1 (
    echo ERROR: protoc-gen-go not found.
    exit /b 1
)

where protoc-gen-go-grpc >nul 2>nul
if errorlevel 1 (
    echo ERROR: protoc-gen-go-grpc not found.
    exit /b 1
)

if not exist "internal\pb" mkdir "internal\pb"

echo.
echo Generating SearchAssistant...

protoc -I "api" ^
    -I "api/google" ^
    --go_out="internal/pb" ^
    --go_opt=paths=source_relative ^
    --go-grpc_out="internal/pb" ^
    --go-grpc_opt=paths=source_relative ^
    "api/searchassistant/v1/search_assistant.proto"

if errorlevel 1 (
    echo ERROR: SearchAssistant generation failed.
    exit /b 1
)

echo.
echo Generating UploadAssistant...

protoc -I "api" ^
    -I "api/google" ^
    --go_out="internal/pb" ^
    --go_opt=paths=source_relative ^
    --go-grpc_out="internal/pb" ^
    --go-grpc_opt=paths=source_relative ^
    "api/models/books.proto" ^
    "api/uploadassistant/v1/upload_assistant.proto"

if errorlevel 1 (
    echo ERROR: UploadAssistant generation failed.
    exit /b 1
)

echo.
echo =====================================
echo   Generation completed successfully!
echo =====================================

endlocal
