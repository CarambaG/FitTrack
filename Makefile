SERVICES=api-gateway auth-service user-profile-service exercise-service workout-plan-service workout-tracking-service progress-analytics-service recommendation-service notification-service file-service audit-service
TEST_PACKAGES=./pkg/... ./services/api-gateway/... ./services/auth-service/... ./services/user-profile-service/... ./services/exercise-service/... ./services/workout-plan-service/... ./services/workout-tracking-service/... ./services/progress-analytics-service/... ./services/recommendation-service/... ./services/notification-service/... ./services/file-service/... ./services/audit-service/...

.PHONY: test build compose-up compose-down migrate

test:
	go test $(TEST_PACKAGES)

build:
	for service in $(SERVICES); do (cd services/$$service && go build ./cmd); done

compose-up:
	docker compose up --build

compose-down:
	docker compose down -v

migrate:
	@echo "Run golang-migrate per service, for example:"
	@echo "migrate -path services/auth-service/migrations -database $$AUTH_DATABASE_URL up"
