FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o gossip-mesh-visualizer .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/gossip-mesh-visualizer .
COPY --from=builder /app/web ./web

EXPOSE 8080
ENTRYPOINT ["./gossip-mesh-visualizer"]
CMD ["--port", "8080", "--nodes", "8"]
