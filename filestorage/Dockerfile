FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache git ca-certificates
RUN go build -o /out/filestorage ./cmd/app

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/filestorage /usr/local/bin/filestorage
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/filestorage"]
