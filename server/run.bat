go install github.com/swaggo/swag/cmd/swag@latest
go mod tidy
swag fmt
swag init

go run . 