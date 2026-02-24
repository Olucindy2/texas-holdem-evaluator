FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/server .

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /bin/server /app/server
COPY public /app/public

EXPOSE 8080

CMD ["/app/server"]
