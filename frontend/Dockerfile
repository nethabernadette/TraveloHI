# ---- Stage 1: build -------------------------------------------------------
# Install deps and compile the production bundle. We use a named stage so
# only the dist/ output travels to the final image.
FROM node:20-alpine AS build

WORKDIR /app

# Copy manifests first so the layer is cached unless deps change.
COPY package.json package-lock.json ./
RUN npm ci

# Copy everything else (vite.config, tsconfig, src/, public/, scripts/).
# node_modules/ and dist/ are gitignored and won't be present in the build
# context, so this is always a clean source-only copy.
COPY . .

# VITE_* variables must be available at BUILD time — Vite bakes them into
# the bundle via import.meta.env.*. We accept them as ARGs so docker-compose
# can forward them from .env without baking real secrets into the image
# layer cache.
ARG VITE_GRPC_WEB_URL=http://localhost:8080
ARG VITE_RECAPTCHA_SITE_KEY=
ARG VITE_CHAT_WS_URL=ws://localhost:9108
ARG VITE_GAME_WS_URL=ws://localhost:9109

# Re-export as environment variables so Vite picks them up during the build.
ENV VITE_GRPC_WEB_URL=$VITE_GRPC_WEB_URL
ENV VITE_RECAPTCHA_SITE_KEY=$VITE_RECAPTCHA_SITE_KEY
ENV VITE_CHAT_WS_URL=$VITE_CHAT_WS_URL
ENV VITE_GAME_WS_URL=$VITE_GAME_WS_URL

# `npm run build` runs `tsc --noEmit && vite build`. Output lands in dist/.
RUN npm run build

# ---- Stage 2: serve -------------------------------------------------------
# Serve the static bundle with nginx. No Node runtime in the final image.
FROM nginx:1.27-alpine

# Copy the compiled assets.
COPY --from=build /app/dist /usr/share/nginx/html

# Replace the default nginx config so:
#   - The app is served on port 80 (standard; compose maps it to 5174).
#   - All unknown paths fall back to /index.html (React Router client-side
#     routing — without this, direct navigation to /hotel/123 returns 404).
#   - Gzip is enabled for JS/CSS assets.
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
