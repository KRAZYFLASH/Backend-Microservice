FROM golang:1.21-alpine AS build
RUN apk --no-cache add gcc g++ make ca-certificates
WORKDIR /go/src/github.com/KRAZYFLASH/microservice-golang-1
COPY go.mod go.sum ./
RUN go mod download
COPY catalog catalog
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o /go/bin/app ./catalog/cmd/catalog

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /usr/bin
COPY --from=build /go/bin .
EXPOSE 8081
CMD ["app"]