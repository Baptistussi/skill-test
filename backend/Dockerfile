FROM node:latest
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
ADD .env .env.example
EXPOSE 5007
CMD ["npm", "start"]