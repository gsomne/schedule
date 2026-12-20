# Сборка в три этапа: клиент, сервер, итоговый образ только с нужными файлами.

FROM node:22-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /para ./cmd/para

FROM alpine:3.22
RUN adduser -D -H para
COPY --from=api /para /usr/local/bin/para
COPY --from=web /web/dist /srv/www
ENV STATIC_DIR=/srv/www ADDR=:8080
USER para
EXPOSE 8080
ENTRYPOINT ["para"]
