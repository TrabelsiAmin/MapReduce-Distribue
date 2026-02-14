# Dockerfile for MapReduce Master and Worker Services
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

WORKDIR /app
COPY . .

# Download dependencies
RUN go mod download

# Build both master and worker
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o master ./cmd/master
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worker ./cmd/worker

# Final stage - minimal runtime image
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy built binaries from builder
COPY --from=builder /app/master .
COPY --from=builder /app/worker .
COPY --from=builder /app/input ./input
COPY --from=builder /app/web ./web

# Create volumes for output files
VOLUME ["/root/outputs"]

# Default is master, can override with 'worker' argument
ENTRYPOINT ["/root/master"]

# Default parameters for master
CMD ["-job", "testjob", "-files", "input/input1.txt,input/input2.txt", "-nreduce", "2"]
