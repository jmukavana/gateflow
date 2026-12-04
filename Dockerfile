# syntax=docker/dockerfile:1

FROM node:24-alpine AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY resources ./resources
COPY vite.config.ts tsconfig.json ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /app
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /gateflow .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget \
	&& addgroup -g 10001 -S gateflow \
	&& adduser -u 10001 -S -G gateflow -H -s /sbin/nologin gateflow
WORKDIR /app
COPY --from=backend /gateflow /usr/local/bin/gateflow
USER 10001:10001
EXPOSE 8000
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
	CMD wget -qO- http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["/usr/local/bin/gateflow"]
