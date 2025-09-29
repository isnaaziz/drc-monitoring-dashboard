FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates postgresql-client sudo
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/resync.sh /usr/local/bin/drc-resync.sh
RUN chmod +x /usr/local/bin/drc-resync.sh

EXPOSE 8080
CMD ["./main"]
