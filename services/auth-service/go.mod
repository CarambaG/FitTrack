module fittrack/services/auth-service

go 1.25.0

require (
	fittrack/pkg v0.0.0
	golang.org/x/crypto v0.52.0
	google.golang.org/grpc v1.75.1
)

require (
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgx/v5 v5.9.2 // indirect
)

replace fittrack/pkg => ../../pkg
