FROM node:20-alpine
WORKDIR /app

COPY package*.json ./
RUN npm ci

# copie o resto do projeto
COPY . .

EXPOSE 5173
# --host para expor fora do container
CMD ["npm","run","dev","--","--host","0.0.0.0"]
