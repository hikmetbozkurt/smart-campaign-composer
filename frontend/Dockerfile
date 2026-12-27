FROM node:24-alpine AS source
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .

FROM source AS build
RUN npm run build

# Brings the browsers. The version must be the one of @playwright/test in package.json.
FROM mcr.microsoft.com/playwright:v1.66.1-noble AS e2e
WORKDIR /src
COPY --from=source /src .
CMD ["npx", "playwright", "test"]

FROM nginx:1-alpine AS web
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
