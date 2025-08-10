# Go Project

## Prerequisites
- Install [Go](https://go.dev/doc/install) (version 1.18+ recommended)
- Ensure `$GOPATH/bin` is in your system `PATH`

---

## Quick Run (Single Command)

You can build and run the project in one step:
```bash
go run .



# Step 1: Initialize module (only run if go.mod does not exist)
go mod init <module-name>

# Step 2: Download dependencies
go mod tidy
# Step 3: Build the binary (output binary named 'app')
go build -o app
# Step 4: Run the binary
./app



$ go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28
$  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2



grpc-gateway → Instead of writing both REST and gRPC handlers yourself, you can generate a REST → gRPC reverse proxy from .proto. This automatically maps HTTP/JSON requests to gRPC calls.

Envoy → Use as an API gateway to translate HTTP/JSON → gRPC without code changes.


