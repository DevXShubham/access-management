FROM golang:1.27.3-bookworm AS builder

WORKDIR /app

# c compiler for CGO and sqlite
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev \
    && rm -rf /var/lib/apt/lists/* 

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /out
RUN CGO_ENABLED=1 
RUN go build -o /out/access-management .

FROM debian:bookworm-slim

WORKDIR /app

RUN mkdir -p /app/database /app/logs

COPY --from=builder /out/access-management .

EXPOSE 8080

CMD ["./access-management"]
