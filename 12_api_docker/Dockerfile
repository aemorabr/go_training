FROM golang:1.20-alpine AS build
WORKDIR /app

# Install git in case modules require VCS access
RUN apk add --no-cache git

COPY go.mod ./
RUN go mod download || true
COPY . .

# Build a small static binary for Linux (use repository-relative path)
ENV CGO_ENABLED=0
RUN go build -ldflags "-s -w" -o /app/api ./12_api_docker/cmd/api

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /root/
COPY --from=build /app/api /root/api
EXPOSE 8080
ENTRYPOINT ["/root/api"]
