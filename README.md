# Hightalent Test
Для запуска:
```sh
cp .env_example .env
docker compose up -d
go run cmd/scripts/main.go migration up
```

```sh
go run cmd/scripts/main.go migration up
go run cmd/scripts/main.go migration down
go run cmd/scripts/main.go migration create <migration-name>
```

