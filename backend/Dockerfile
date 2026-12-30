FROM golang:1.26.4-alpine
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /api ./cmd/api

EXPOSE 8080
CMD ["/api"]
