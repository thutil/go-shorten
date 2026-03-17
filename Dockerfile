FROM golang:1.25-alpine

WORKDIR /go-shorten
COPY . .
RUN go mod tidy
RUN go build -o shorten main.go
ENV APP_URL="https://link.thutil.com"
EXPOSE 8080
CMD ["./shorten"]