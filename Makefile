include .env
export

migrate-auth-up:
	@migrate -path ./services/auth-service/migrations -database ${AUTH_CONN_STRING} up

migrate-auth-down:
	@migrate -path ./services/auth-service/migrations -database ${AUTH_CONN_STRING} down
