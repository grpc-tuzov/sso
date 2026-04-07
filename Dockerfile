FROM golang:1.25.5-alpine

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN mkdir -p build && go build -o build/sso cmd/sso/main.go
CMD ["./build/sso"]