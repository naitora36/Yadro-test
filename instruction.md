## Чтобы запустить приложение введите команду:
### Docker
```docker compose run --rm app```
### Локально
```go run main.go```

## Чтобы запустить тесты введите команду:
### Docker:
```docker compose run --rm test go test -v ./internal/engine```
### Локально
```go test -v ./internal/engine```

## Вы можете изменить файлы по умолчанию в директории ./data/ или указать пути к собственным файлам через флаги:
### Docker
```docker-compose run --rm app -config /data/my-config.json -input /data/my-input```
### Локально
```go run main.go -config /data/my-config.json -input /data/my-input```

