include .env
export

service-run:
	go run main.go 

migrate-up:
	migrate -path migrations -database ${CONN_STRING}

migrate-down:
	migrate -path migrations -database ${CONN_STRING}