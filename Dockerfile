FROM golang:1.24 as builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . ./

# install goose for migrations (requires Go >= 1.23)
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY --from=builder /app/server /app/server
COPY --from=builder /app/migrations /app/migrations

ENV HTTP_PORT=8080
EXPOSE 8080

CMD ["/app/server"]


