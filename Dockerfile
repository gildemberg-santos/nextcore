# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM node:24-alpine AS web
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts
COPY . .
ARG VITE_SITE_URL=""
ARG VITE_CONTACT_EMAIL=""
ARG VITE_CONTACT_WHATSAPP=""
ARG VITE_CONTACT_LINKEDIN=""
RUN npm run build

FROM nginx:alpine
COPY --from=api /out/api /app/api
COPY --from=web /src/dist /usr/share/nginx/html
COPY deploy/nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --chmod=755 deploy/docker-entrypoint.sh /docker-entrypoint.sh

ENV PORT=8080
ENV API_PORT=3000
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=5 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/healthz" >/dev/null || exit 1

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD []
