# Frontend assets
FROM node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
RUN npm run build

# The application binary
FROM golang:1.27-alpine AS app
ENV GOTOOLCHAIN=auto CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 app
WORKDIR /srv
COPY --from=app /out/app ./app
COPY --from=assets /src/public ./public
COPY docker/start.sh ./start.sh
RUN mkdir -p storage/app storage/framework storage/logs && chown -R app:app storage
USER app
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8000/up || exit 1
CMD ["./start.sh"]
