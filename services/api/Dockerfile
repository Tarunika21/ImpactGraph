FROM golang:1.27.2-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download
RUN go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/impactgraph-api .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/impactgraph-api ./impactgraph-api

EXPOSE 8080

ENTRYPOINT ["./impactgraph-api"]