# Custom User Manager RESTful API

Легковесный http-server с логгированием и основой для аунтефикации на Go

_Проект сугубо учебный, для реального выпуска и экспулатации не готов_

## Структура
- Обработчики
- Сервис (бизнес-логика)
- Репозиторий
- Логгер

## Запуск

Для тестирования использовалась утилита curl

1. Авторизация
2. Создание пользователя
3. Просмотр пользователя
4. Обновление пользователя
5. Удаление пользователя

```bash
curl -v X POST http://127.0.0.1:8080/users/auth -H 'Content-Type: application/json' '{"id": 1, "login": "admin", "password": "123", "reading": true, "writing": false}'
curl -v X POST http://127.0.0.1:8080/users -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{"id": 1, "name": "Alex", "age": 18}'
curl -v http://127.0.0.1:8080/users/1 -H 'Authorization: Bearer <token>'
curl -v X UPDATE http://127.0.0.1:8080/users/update -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{"id": 1, "name": "Alex", "age": 19}'
curl -v X DELETE http://127.0.0.1:8080/users/delete/1 -H 'Authorization: Bearer <token>'
```
