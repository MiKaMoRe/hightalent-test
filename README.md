# Hightalent Test
API-сервис с вопросами и ответам.
У клиентов есть возможность создавать вопросы и ответы к ним.

Для запуска:
```sh
cp .env_example .env
docker compose up -d
go run cmd/scripts/main.go migration up
```


Для управления миграциями
```sh
go run cmd/scripts/main.go migration up
go run cmd/scripts/main.go migration down
go run cmd/scripts/main.go migration create <migration-name>
```

Скрипты для теста
```sh
curl -d '{"text": "New question"}' localhost:8080/questions
curl -d '{"name": "Roma"}' localhost:8080/users
curl -d '{"text": "New answer", "user_id": 1}' localhost:8080/questions/1/answers
curl localhost:8080/questions
curl localhost:8080/questions/1
curl localhost:8080/answers/1
curl -X DELETE localhost:8080/answers/1
curl -X DELETE localhost:8080/questions/1
```
