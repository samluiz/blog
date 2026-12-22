FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/bin/main ./cmd/main.go

FROM node:22-alpine AS tailwind

WORKDIR /app

COPY ./static/css/main.css ./static/css/
COPY ./tailwind.config.js ./
COPY ./views ./views
RUN npm install --no-save tailwindcss@3.4.17 @tailwindcss/typography@0.5.16
RUN npx tailwindcss -i ./static/css/main.css -o ./static/css/tailwind.css --minify

FROM alpine:3.21 AS run

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=build --chown=appuser:appgroup /app/bin/main ./main
COPY --from=build --chown=appuser:appgroup /app/static ./static
COPY --from=build --chown=appuser:appgroup /app/views ./views
COPY --from=tailwind --chown=appuser:appgroup /app/static/css/tailwind.css ./static/css/tailwind.css

USER appuser

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:3000/healthz || exit 1

ENTRYPOINT ["./main"]
