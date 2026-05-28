run:
	@go run cmd/app/main.go

migrate-create:
	@migrate create -ext sql -dir migrations $(name)

migrate-up:
	@go run cmd/migrate/migrate.go up

migrate-down:
	@go run cmd/migrate/migrate.go down
rm:
	@docker volume rm investsearch_postgres_data
docker-up:
	@docker compose up --build

docker-down:
	@docker compose down

build:
	go build -o bin/main_app cmd/app/main.go
	go build -o bin/migrate_tool cmd/migrate/migrate.go

clean:
	rm -rf bin/
	docker compose down -v
	docker system prune -f

rebuild: clean docker-up