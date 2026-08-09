# Stage 1: Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod/go.sum first so Docker caches dependency downloads
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /gpo-server ./cmd/gpo-server

# Stage 2: Run (minimal image, no Go toolchain)
FROM alpine:3.19

RUN apk add --no-cache ca-certificates git && \
    git config --system user.email "gpo-bot@example.com" && \
    git config --system user.name "GPO Control Plane"

COPY --from=builder /gpo-server /usr/local/bin/gpo-server

EXPOSE 8080

ENTRYPOINT ["gpo-server"]