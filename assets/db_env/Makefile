
up:
	docker compose -f ./compose.yaml up
down:
	docker compose -f ./compose.yaml down 
inspect:
	docker compose exec db psql -U app -d app
get_go:
	wget -qO- https://go.dev/dl/go1.27.5.linux-amd64.tar.gz | tar -C ~/.local -xz
get_sqlc:
	go mod download && go install tool
gen_sqlc:
	go tool sqlc generate -f sql_sqlc/sqlc.yaml && go mod tidy

