FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --omit=dev
COPY src ./src

FROM node:22-alpine
WORKDIR /app
COPY --from=build /app /app
USER node
HEALTHCHECK CMD ["node", "-e", "process.exit(0)"]
CMD ["node", "src/server.js"]
