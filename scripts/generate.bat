```bat
@echo off
setlocal

REM Move to project root
cd /d "%~dp0.." || exit /b 1

echo =====================================
echo   SmartUnix Protobuf Code Generator
echo =====================================

REM Check required tools
for %%T in (
    protoc
    protoc-gen-go
    protoc-gen-go-grpc
    protoc-gen-grpc-gateway
    protoc-gen-openapiv2
) do (
    where %%T >nul 2>nul
    if errorlevel 1 (
        echo ERROR: %%T is not installed or not in PATH.
        exit /b 1
    )
)

REM Check required proto files
if not exist "api\google\api\annotations.proto" (
    echo ERROR: Google API annotations.proto not found.
    exit /b 1
)

if not exist "api\models\book_models.proto" exit /b 1
if not exist "api\rag\rag_service.proto" exit /b 1

REM Create output directories
if not exist "internal\pb" mkdir "internal\pb"
if not exist "internal\pb\swagger" mkdir "internal\pb\swagger"

REM Generate protobuf and gRPC code
echo Generating protobuf and gRPC code...

protoc -I "./api" ^
    --go_out="./internal/pb" ^
    --go_opt=paths=source_relative ^
    --go-grpc_out="./internal/pb" ^
    --go-grpc_opt=paths=source_relative ^
    "./api/models/book_models.proto" ^
    "./api/rag/rag_service.proto"

if errorlevel 1 (
    echo ERROR: Protobuf generation failed.
    exit /b 1
)

REM Generate gRPC-Gateway code
echo Generating gRPC-Gateway code...

protoc -I "./api" ^
    --grpc-gateway_out="./internal/pb" ^
    --grpc-gateway_opt=paths=source_relative ^
    "./api/rag/rag_service.proto"

if errorlevel 1 (
    echo ERROR: gRPC-Gateway generation failed.
    exit /b 1
)

REM Generate Swagger documentation
echo Generating Swagger documentation...

protoc -I "./api" ^
    --openapiv2_out="./internal/pb/swagger" ^
    --openapiv2_opt logtostderr=true ^
    "./api/rag/rag_service.proto"

if errorlevel 1 (
    echo ERROR: Swagger generation failed.
    exit /b 1
)

echo.
echo =====================================
echo   Generation completed successfully!
echo =====================================

endlocal