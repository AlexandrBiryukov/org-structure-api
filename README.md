# API организационной структуры

Стек: net/http, GORM, PostgreSQL, goose, Docker Compose.

## Запуск из папки проекта
```bash
docker-compose up --build
```

API: http://localhost:8080

## Эндпоинты
- POST /departments
- POST /departments/{id}/employees
- GET /departments/{id}?depth=1..5&include_employees=true|false
- PATCH /departments/{id}
- DELETE /departments/{id}?mode=cascade|reassign&reassign_to_department_id=...
