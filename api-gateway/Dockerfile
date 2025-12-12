FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache git ca-certificates
RUN go build -o /out/api-gateway ./cmd/app

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/api-gateway /usr/local/bin/api-gateway
EXPOSE 8085
ENTRYPOINT ["/usr/local/bin/api-gateway"]
