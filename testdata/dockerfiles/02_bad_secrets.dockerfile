FROM node:18
ARG NPM_TOKEN=supersecret
ENV API_KEY=hardcoded-in-layer
RUN echo "password=123" >> /tmp/x
CMD ["node", "server.js"]
