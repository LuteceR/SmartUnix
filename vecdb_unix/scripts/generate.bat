
@echo off
setlocal

cd /d "%~dp0.." || exit /b 1

echo =====================================
echo   SmartUnix Protobuf Code Generator
echo =====================================

REM Check required tools
for %%T in (protoc protoc-gen-go protoc-gen-go-grpc) do (
    where %%T >nul 2>nul
    if errorlevel 1 (
        echo ERROR: %%T is not installed or not in PATH.
        exit /b 1
    )
)

REM Check Google API definitions
if not exist "api\google\api\http.proto" (
    echo ERROR: api\google\api\http.proto not found.
    exit /b 1
)

REM Create output directory
if not exist "internal\pb" mkdir "internal\pb"

protoc -I "./api" ^
    --go_out="./internal/pb" ^
    --go_opt=paths=source_relative ^
    --go-grpc_out="./internal/pb" ^
    --go-grpc_opt=paths=source_relative ^
    "./api/models/book_models.proto" ^
    "./api/rag/rag_service.proto"

REM swagger generation
protoc -I "./api" ^
    -I "./api/google/api" ^
    --openapiv2_out="./internal/pb/swagger" ^
    --openapiv2_opt logtostderr=true ^
    "./api/models/book_models.proto" ^
    "./api/rag/rag_service.proto"

if errorlevel 1 exit /b 1

echo.
echo =====================================
echo   Generation completed successfully!
echo =====================================

endlocal
