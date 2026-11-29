FROM golang:1.27

WORKDIR /workspace

COPY go.mod ./
COPY . .

EXPOSE 4173

CMD ["go", "run", "./cmd/sitegen", "-serve", "0.0.0.0:4173"]
