FROM golang:1.22 as builder
WORKDIR /src
COPY . .
RUN go build -o /out/spoolcatcher ./cmd/spoolcatcher


FROM debian:stable-slim
RUN apt-get update && apt-get install -y poppler-utils mupdf ghostscript tesseract-ocr && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /out/spoolcatcher /usr/local/bin/spoolcatcher
COPY config.sample.yaml /app/config.yaml
EXPOSE 9100 8080
VOLUME ["/app/data","/app/logs"]
CMD ["spoolcatcher","--config","/app/config.yaml"]