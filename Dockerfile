FROM golang:1.27-alpine

COPY . /app
WORKDIR /app

RUN go build -o app
ENTRYPOINT ["./app"]
