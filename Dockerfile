FROM golang:1.25.1-alpine AS base

WORKDIR /app
RUN apk add --no-cache git ca-certificates && update-ca-certificates
COPY go.mod go.sum* ./
RUN set -e; \
	for i in 1 2 3 4 5; do \
		go mod download && break; \
		echo "go mod download failed (attempt $i), retrying..."; \
		sleep 3; \
	done

COPY . .
RUN go build -o /usr/local/bin/repclub-server ./cmd/server
EXPOSE 8080
CMD ["/usr/local/bin/repclub-server"]
