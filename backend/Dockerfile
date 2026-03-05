# syntax=docker/dockerfile:1
# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o /out/search-api ./cmd/server

# Runtime stage
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=builder /out/search-api ./search-api
# Default envs (override in k8s/compose)
ENV ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["./search-api"]
