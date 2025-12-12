FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache git ca-certificates
RUN go build -o /out/analysis ./cmd/app

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/analysis /usr/local/bin/analysis
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/analysis"]
