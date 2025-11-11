### API-сервис вопросов и ответов (net/http, GORM, PostgreSQL, goose, Docker)

#### Запуск
- Создать `.env` или экспортировать переменные окружения (см. пример ниже).
- Поднять всё в Docker:

```bash
docker compose up --build
```

Сервис будет доступен на `http://localhost:8080`.

#### Переменные окружения
```bash
APP_ENV=dev
HTTP_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=qa
DB_SSLMODE=disable
```

В Docker эти значения задаются через `docker-compose.yml`.

#### Локальная разработка
```bash
# запустить сервер локально
make run

# применить миграции к локальной БД
make migrate-up
```

#### Миграции
```bash
# создать новую миграцию
make goose-create name=feature_change

# применить/откатить
make migrate-up
make migrate-down
```

#### Эндпоинты
- GET `/questions/` — список вопросов
- POST `/questions/` — создать вопрос `{ "text": "..." }`
- GET `/questions/{id}` — вопрос с ответами
- DELETE `/questions/{id}` — удалить вопрос (каскадно удалит ответы)
- POST `/questions/{id}/answers/` — создать ответ `{ "user_id": "<uuid>", "text": "..." }`
- GET `/answers/{id}` — получить ответ
- DELETE `/answers/{id}` — удалить ответ

#### Замечания по реализации
- Чистый `net/http` без стороннего роутера.
- GORM для доступа к PostgreSQL.
- Каскадное удаление ответов настроено на уровне БД.
- Логи — стандартный `log` с уровнем детализации в dev.


