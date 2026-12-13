# syntax=docker/dockerfile:1

# Frontend build: install locked dependencies and compile the Svelte SPA.
FROM node:22-alpine AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build
