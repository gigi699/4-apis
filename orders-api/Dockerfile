FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod main.go ./

RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o orders-api .

FROM alpine:3.21

WORKDIR /app

COPY --from=build /app/orders-api .

RUN mkdir -p /data

ENV DB_PATH=/data/orders.db

EXPOSE 8002

CMD ["./orders-api"]