include .env
export

migrate-auth-up:
	@migrate -path ./services/auth-service/migrations -database ${AUTH-CONN-STRING} up

migrate-auth-down:
	@migrate -path ./services/auth-service/migrations -database ${AUTH-CONN-STRING} down
