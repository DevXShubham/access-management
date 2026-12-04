
# stage1: build
FROM golang:1.27.3-bookworm AS builder

WORKDIR /app

# c compiler for CGO and sqlite
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev \
    && rm -rf /var/lib/apt/lists/*

# dependencies 
COPY go.mod go.sum ./
RUN go mod download

# copy source code to /app
COPY . .

# compile application
RUN mkdir -p /out
RUN CGO_ENABLED=1 
RUN go build -o /out/access-management .

# stage2: runtime image
FROM debian:bookworm-slim

WORKDIR /app

# required directories
RUN mkdir -p /app/database /app/logs

# copy executable to /app
COPY --from=builder /out/access-management .

EXPOSE 8080

# run the application
CMD ["./access-management"]
