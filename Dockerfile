# Multi-stage build for the Pattern Asset Traceability & Color Scheme Platform.
# Stage 1 builds the Go binary; stage 2 builds the Vue frontend; stage 3 composes
# the minimal runtime image and serves both via the single Go HTTP server.

FROM golang:1.24-alpine AS backend-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/pattern-server ./cmd/server

FROM node:22-alpine AS frontend-build
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npx vue-tsc --noEmit && npx vite build

FROM alpine:3.20 AS runtime
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=backend-build /out/pattern-server /app/pattern-server
COPY --from=frontend-build /web/dist /app/web/dist
COPY migrations /app/migrations
COPY api/openapi /app/api/openapi
ENV HTTP_ADDR=:8080 \
    STORAGE_ROOT=/app/var/storage \
    CORS_ORIGINS=*
USER app
EXPOSE 8080
ENTRYPOINT ["/app/pattern-server"]
