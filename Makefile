include .env
export

service-run:
	@go run main.go 

service-deploy:
	docker compose up -d application

service-undeploy:
	docker compose down application

migrate-up:
	migrate -path migrations -database ${CONN_STRING}

migrate-down:
	migrate -path migrations -database ${CONN_STRING}