# Сайт турклуба «Спутник»

Go, PostgreSQL, templ. Сервер отдаёт готовый HTML.

## Запуск

Нужны Go 1.27+ и Docker.

```bash
cp .env.example .env
make db     # PostgreSQL на порту 5433
make run    # http://127.0.0.1:8000
```

Вместо `make db` можно взять любой другой PostgreSQL: укажите его в `DATABASE_URL`.

## Команды

```bash
make generate    # Go-код из файлов .templ
make format
make lint
make test        # нужна база: make db
make build-push  # образ в registry.lab.tk-sputnik.org
```

## Настройки

| Переменная | Значение |
|---|---|
| `DATABASE_URL` | адрес PostgreSQL, обязательна |
| `ADDR` | адрес сервера, по умолчанию `:8000` |

Первый зарегистрированный пользователь становится владельцем сайта и может назначать админов. На новом сайте
зарегистрируйте аккаунт владельца сразу после запуска, пока адрес не узнали другие.

Миграции из `internal/db/migrations` применяются при запуске сервера.

Прокси должен передавать `X-Forwarded-Proto: https`, чтобы cookie сессии получала флаг `Secure`.

`GET /healthz` отвечает 200, если база доступна, иначе 503.
