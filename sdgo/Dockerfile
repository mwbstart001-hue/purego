FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git make gcc g++ musl-dev

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o sdgo-server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

RUN mkdir -p /app/lib /app/models /app/output

WORKDIR /app

COPY --from=builder /build/sdgo-server .
COPY lib/libstable-diffusion.so /app/lib/

ENV LD_LIBRARY_PATH=/app/lib
ENV SD_LIBRARY_PATH=/app/lib/libstable-diffusion.so

EXPOSE 8080

CMD ["./sdgo-server"]
