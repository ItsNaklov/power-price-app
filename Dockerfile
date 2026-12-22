FROM golang:1.27.5-alpine AS builder

WORKDIR /src


COPY go.mod go.sum ./
RUN go mod download



COPY . .


RUN CGO_ENABLED=0 GOOS=linux go build \
  -trimpath \
  -ldflags="-s -w" \
  -o /out/api \
  ./cmd/api/




FROM alpine:3.23


RUN apk upgrade --no-cache \
  && apk add --no-cache ca-certificates

WORKDIR /app


COPY --from=builder --chown=65532:65532 /out/api /app/api


USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app/api"]
