FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o todo-server .

FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /app/todo-server ./todo-server
COPY --from=builder /app/web ./web

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

VOLUME ["/data"]
EXPOSE 7540

CMD ["./todo-server"]
