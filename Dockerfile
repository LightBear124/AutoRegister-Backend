FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o webapp-lab1-go ./cmd/webapp-lab1-go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/webapp-lab1-go ./webapp-lab1-go
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/resources ./resources

EXPOSE 8080

CMD ["./webapp-lab1-go"]