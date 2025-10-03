FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY docs ./docs

RUN go build -o h3travel main.go

EXPOSE 8080
CMD ["./h3travel"]