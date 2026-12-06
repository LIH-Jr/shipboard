# 1. Build the UI
FROM node:24-alpine AS ui
WORKDIR /src/ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ ./
RUN npm run build

# 2. Build one static Go binary with the UI inside
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /src/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /shipboard ./cmd/shipboard \
 && mkdir -p /data

# 3. Nothing else: no shell, no package manager, non-root
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /shipboard /shipboard
COPY --from=build --chown=65532:65532 /data /data
USER 65532:65532
ENV DB_PATH=/data/shipboard.db ADDR=:8080
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD ["/shipboard", "-healthcheck"]
ENTRYPOINT ["/shipboard"]
