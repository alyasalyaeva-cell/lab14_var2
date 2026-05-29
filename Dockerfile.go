FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY collector/ ./collector/
RUN CGO_ENABLED=0 GOOS=linux go build -o collector ./collector/

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/collector /collector
ENTRYPOINT ["/collector"]
