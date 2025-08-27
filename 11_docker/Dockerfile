FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o app ./

FROM alpine:latest
WORKDIR /root/
COPY --from=build /app/app .
CMD ["./app"]
