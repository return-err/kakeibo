FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/kakeibo ./cmd/kakeibo

FROM debian:trixie-slim
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    curl && \
    rm -rf /var/lib/apt/lists/*
COPY --from=build /out/kakeibo /kakeibo
EXPOSE 8080
ENTRYPOINT ["/kakeibo"]