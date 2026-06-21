FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o shuttle-server .

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
RUN mkdir -p /app/data

COPY --from=builder /app/shuttle-server /app/shuttle-server

ENV PORT=8539
ENV DB_PATH=/app/data/shuttle.db

EXPOSE 8539

CMD ["/app/shuttle-server"]
