FROM node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
RUN npm run build

FROM golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.23
RUN adduser -D -H -u 10001 document
WORKDIR /app
COPY --from=binary /out/app ./app
COPY public ./public
COPY --from=assets /src/public/build ./public/build
COPY --chown=10001 storage ./storage
USER 10001

ENV APP_NAME=Document \
    APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000
EXPOSE 8000
HEALTHCHECK --interval=10s --start-period=20s CMD ["sh", "-c", "wget -qO /dev/null http://127.0.0.1:8000/up || exit 1"]

# Migrations and seeders are safe to rerun: the admin and default tags are only created when missing.
CMD ["sh", "-c", "./app migrate --force && ./app db:seed --force && exec ./app"]
