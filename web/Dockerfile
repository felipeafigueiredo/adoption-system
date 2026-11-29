# Estágio 1: constrói o front (precisa de Node só aqui).
FROM node:24-alpine AS build
WORKDIR /app
# package*.json primeiro: se as dependências não mudaram, o Docker reaproveita esta camada.
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Estágio 2: só o nginx e os arquivos estáticos. Sem Node, sem código-fonte.
FROM nginx:1.28-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
