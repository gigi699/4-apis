FROM node:22-bookworm-slim AS build

WORKDIR /app

RUN apt-get update && apt-get install -y \
    python3 make g++ \
    && rm -rf /var/lib/apt/lists/*

COPY package.json .

RUN npm install --omit=dev

FROM node:22-bookworm-slim

WORKDIR /app

COPY --from=build /app/node_modules ./node_modules

COPY package.json index.js ./

RUN mkdir -p /data

ENV DB_PATH=/data/products.db

EXPOSE 8003

CMD ["npm", "start"]