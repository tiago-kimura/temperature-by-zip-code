run:
	docker-compose up --build

test:
	go test ./... -v

build:
	docker build -t go-cep-weather .

clean:
	docker-compose down -v
	docker system prune -af