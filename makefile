run:
docker-compose up --build


test:
go test ./... -v


build:
docker build -t go-cep-weather .