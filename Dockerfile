# Use a smaller base image
FROM golang:1.20-alpine3.18 AS builder

LABEL MAINTAINER="magniang, iyossang, moustapndiaye, oulam, djibsow"

WORKDIR /app

RUN apk update && \
    apk add --no-cache bash tree gcc musl-dev

# Copy only necessary files and directories
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o forum

# Remove unnecessary dependencies and cleanup
RUN apk del gcc musl-dev && \
    rm -rf /var/cache/apk/* && \
    rm -rf /tmp/*

# Use a smaller base image for the final image
FROM alpine:3.18

# Copy the built binary from the builder stage
COPY --from=builder /app/forum /app/prunescript.sh /app/

WORKDIR /app

# Make the script executable
RUN chmod +x prunescript.sh

ENTRYPOINT ["./prunescript.sh"]
CMD ["./forum"]
