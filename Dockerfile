FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o game-controller main.go

FROM alpine:3.19
# Installer kubectl pour que le backend puisse piloter le cluster
RUN apk add --no-cache curl \
    && curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl" \
    && chmod +x kubectl \
    && mv kubectl /usr/local/bin/
WORKDIR /root/
COPY --from=builder /app/game-controller .
COPY --from=builder /app/static ./static
# On suppose que les YAMLs chaos sont montés via ConfigMap dans /chaos
CMD ["./game-controller"]