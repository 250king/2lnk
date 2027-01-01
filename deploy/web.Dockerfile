# syntax=docker/dockerfile:1

FROM node:24-alpine AS base
RUN apk add --no-cache libc6-compat
WORKDIR /app

# Install dependencies only when needed
FROM base AS deps
RUN apk add --no-cache python3 make g++
COPY package.json package-lock.json ./
COPY apps/web/package.json ./apps/web/package.json
RUN npm ci

# Build the web app
FROM base AS builder
COPY --from=deps /app/node_modules ./node_modules
COPY package.json package-lock.json ./
COPY apps/web/package.json ./apps/web/package.json
COPY apps/web ./apps/web
RUN npm run build -w @2lnk/web

# Production dependencies only
FROM base AS prod-deps
RUN apk add --no-cache python3 make g++
COPY package.json package-lock.json ./
COPY apps/web/package.json ./apps/web/package.json
RUN npm ci --omit=dev

# Production image
FROM base AS runner
ENV NODE_ENV=production
ENV TZ=Asia/Shanghai
ENV HOST=0.0.0.0
ENV PORT=3000
ENV GEOIP_CACHE_DIR=/app/.cache/geoip

RUN addgroup -S nodejs -g 1001 \
    && adduser -S nextjs -u 1001 \
    && mkdir -p /app/.cache/geoip \
    && chown -R nextjs:nodejs /app/.cache

COPY --from=prod-deps --chown=nextjs:nodejs /app/node_modules ./node_modules
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/package.json ./apps/web/package.json
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/build ./apps/web/build
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/public ./apps/web/public
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/server ./apps/web/server

WORKDIR /app/apps/web
USER nextjs
EXPOSE 3000

CMD ["node", "./server/start.mjs", "./build/server/index.js"]
