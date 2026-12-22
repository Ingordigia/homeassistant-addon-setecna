# https://developers.home-assistant.io/docs/add-ons/configuration#add-on-dockerfile
ARG BUILD_FROM=ghcr.io/home-assistant/base:3.23

# Build the application from source
FROM golang:1.27 AS build-stage
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/main.go

# Deploy the application binary into a lean image
FROM ${BUILD_FROM}
COPY rootfs /
COPY --from=build-stage /app/app /usr/bin/app

LABEL \
    org.opencontainers.image.title="Home Assistant Add-on: Setecna add-on" \
    org.opencontainers.image.description="Setecna add-on to use to integrate Setecna REG system with Home Assistant." \
    org.opencontainers.image.source="https://github.com/Ingordigia/homeassistant-addon-setecna" \
    org.opencontainers.image.licenses="Apache License 2.0"
