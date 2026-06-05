FROM node:20-alpine AS build

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

ARG VITE_GRPC_WEB_URL=http://localhost:8080
ARG VITE_RECAPTCHA_SITE_KEY=
ARG VITE_CHAT_WS_URL=ws://localhost:9108
ARG VITE_GAME_WS_URL=ws://localhost:9109

ENV VITE_GRPC_WEB_URL=$VITE_GRPC_WEB_URL
ENV VITE_RECAPTCHA_SITE_KEY=$VITE_RECAPTCHA_SITE_KEY
ENV VITE_CHAT_WS_URL=$VITE_CHAT_WS_URL
ENV VITE_GAME_WS_URL=$VITE_GAME_WS_URL

RUN npm run build

FROM nginx:1.27-alpine

COPY --from=build /app/dist /usr/share/nginx/html

COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
