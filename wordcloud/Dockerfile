FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache git ca-certificates
RUN go build -o /out/wordcloud ./cmd/app

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/wordcloud /usr/local/bin/wordcloud
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/wordcloud"]
