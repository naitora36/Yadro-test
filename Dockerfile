FROM golang:1.25 AS builder

WORKDIR /build

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /build/dungeon_app ./main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /build/dungeon_app .

ENTRYPOINT ["./dungeon_app"]