build:
	@go build -o ./bin/api_server
	@echo "Build finalizado."

run:
	@make build
	@./run.sh

sql_up:
	@echo "Removendo container anterior (se existir)..."
	-docker rm -f postgres

	@echo "Iniciando novo container postgres..."
	@docker run --name postgres \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=1234 \
		-e POSTGRES_DB=tempogo \
		-v postgres_data:/var/lib/postgresql/data \
		-p 5432:5432 \
		-d postgres:17

	@echo "Aguardando PostgreSQL..."
	@until docker exec postgres pg_isready -U postgres; do sleep 1; done
	@echo "PostgreSQL pronto!"


migrate_up:
	@make build
	@go run main.go migrate -o up

migrate_down:
	@make build
	@go run main.go migrate -o down

swag:
	@echo "Atualizando documentação"
	@swag init
	@echo "Documentação atualizada"