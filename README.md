# Тестовое задание

REST API сервис.

## Стек

- Go 1.25, `net/http`
- PostgreSQL 16
- GORM
- Goose (SQL-миграции)
- Docker / docker-compose
- Swagger (swaggo/swag)

---

## Запуск

```bash
make up        # собрать образы, поднять БД, накатить миграции, запустить API
make down      # остановить все контейнеры
make restart   # пересобрать и перезапустить
make logs      # логи всех сервисов
make logs s=api  # логи только API
```

API доступен на `http://localhost:8080`.  
Swagger UI доступен на `http://localhost:8080/swagger/`.  
PostgreSQL доступен на `localhost:5433`.

---

## Команды

```bash
make build    # скомпилировать бинарник в bin/server
make run      # собрать и запустить локально (нужна БД)
make test     # запустить тесты
make lint     # go vet
make swagger  # перегенерировать Swagger docs
make clean    # удалить bin/ и docker-volumes
```

---

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/departments/` | Создать подразделение |
| `GET` | `/departments/{id}` | Получить подразделение с поддеревом |
| `PATCH` | `/departments/{id}` | Переименовать / переместить |
| `DELETE` | `/departments/{id}` | Удалить (cascade или reassign) |
| `POST` | `/departments/{id}/employees/` | Добавить сотрудника |

### Query-параметры GET /departments/{id}

| Параметр | Значения | По умолчанию | Описание |
|----------|----------|--------------|----------|
| `depth` | 0–5 | `1` | Глубина вложенности дочерних подразделений |
| `include_employees` | `true` / `false` | `true` | Включать ли сотрудников в ответ |

### Query-параметры DELETE /departments/{id}

| Параметр | Значения | Описание |
|----------|----------|----------|
| `mode` | `cascade` | Удалить подразделение вместе со всеми потомками и сотрудниками |
| `mode` | `reassign` | Перенести сотрудников и дочерние подразделения в другое |
| `reassign_to_department_id` | `{id}` | Обязателен при `mode=reassign` |

---

## Примечание

- Уникальность имени подразделения проверяется в рамках одного родителя (на корневом уровне — среди всех подразделений без родителя).
- `hired_at` передаётся в формате `YYYY-MM-DD`.
