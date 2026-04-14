FROM golang:1.25-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o torch .

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/torch .
COPY config.yaml /config.yaml

EXPOSE 5005
ENTRYPOINT ["./torch"]
CMD ["-config", "/config.yaml"]
