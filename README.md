# Backend — сервер системы паспортного контроля

Этот файл относится только к **backend-части** проекта.

Backend — это серверная часть приложения. Пользователь не открывает её как обычную страницу сайта. Она принимает запросы от frontend, получает данные из PostgreSQL и возвращает ответы в формате JSON.

Простыми словами: frontend показывает кнопки и страницы, а backend выполняет основную работу с пользователями, рейсами, пассажирами и заявками.

---

## Что умеет backend

- проверять логин и пароль пользователя;
- возвращать список рейсов;
- показывать данные выбранного рейса и его пассажиров;
- создавать черновик заявки;
- добавлять пассажиров в заявку;
- запрещать добавление пассажиров из разных рейсов в одну заявку;
- сохранять решение по каждому пассажиру;
- завершать, отклонять и логически удалять заявки;
- ограничивать доступ оператора данными его терминала;
- подключаться к базе данных PostgreSQL.

---

## Что используется в backend

| Инструмент | Для чего нужен |
| --- | --- |
| Go | Язык программирования серверной части |
| `net/http` | Встроенный HTTP-сервер Go |
| GORM | Упрощает работу Go-кода с базой данных |
| PostgreSQL 16 | Хранит пользователей, рейсы, пассажиров и заявки |
| Docker | Позволяет запускать приложение в изолированном контейнере |
| Docker Compose | Запускает PostgreSQL и Adminer одной командой |
| Adminer | Веб-интерфейс для просмотра таблиц PostgreSQL |

---

## Структура backend

```text
backend/
├── cmd/
│   └── webapp-lab1-go/
│       └── main.go              # Точка запуска сервера
├── internal/
│   ├── api/
│   │   └── server.go            # Маршруты и запуск HTTP-сервера
│   └── app/
│       ├── handler/
│       │   ├── handler.go       # Обработчики HTML-страниц
│       │   ├── api_handler.go   # Обработчики REST API
│       │   └── api_singleton.go # Текущий пользователь API для учебной версии
│       └── repository/
│           ├── database.go      # Подключение к PostgreSQL
│           ├── models.go        # Описание таблиц базы данных
│           └── repository.go    # Запросы к базе данных
├── resources/                   # SQL-скрипты и начальные данные
├── static/                      # Статические файлы старого HTML-интерфейса
├── templates/                   # HTML-шаблоны старого интерфейса
├── Dockerfile                   # Сборка backend в Docker
├── docker-compose.yml           # PostgreSQL и Adminer
├── go.mod                       # Зависимости Go
├── go.sum                       # Точные версии зависимостей Go
└── README.md                    # Этот файл
```

---

## Самый простой запуск

Ниже описан вариант, при котором база данных запускается через Docker, а backend — обычной командой Go. Этот способ удобен для проверки лабораторной работы.

### Что должно быть установлено

- Docker и Docker Compose;
- Go 1.26.1 или новее.

Проверить установку можно так:

```bash
docker --version
docker compose version
go version
```

### Шаг 1. Запустите базу данных

Откройте терминал в папке backend, где лежит `docker-compose.yml`, и выполните:

```bash
docker compose up -d
```

Команда запускает два сервиса:

| Сервис | Адрес | Назначение |
| --- | --- | --- |
| PostgreSQL | `localhost:5433` | База данных проекта |
| Adminer | `http://localhost:8081` | Просмотр таблиц базы данных в браузере |

### Шаг 2. Запустите backend

В той же папке выполните:

```bash
go mod download
go run ./cmd/webapp-lab1-go
```

После запуска backend будет доступен по адресу:

```text
http://localhost:8080
```

REST API будет доступен по адресу:

```text
http://localhost:8080/api
```

---

## Запуск backend через Docker

В папке backend, где лежит `Dockerfile`, выполните:

```bash
docker build -t passport-control-backend .
docker run --rm -p 8080:8080 \
  -e POSTGRES_HOST=host.docker.internal \
  -e POSTGRES_PORT=5433 \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=webapp_lab2 \
  passport-control-backend
```

Перед этим PostgreSQL должен быть запущен командой:

```bash
docker compose up -d
```

> На Linux вместо `host.docker.internal` может потребоваться дополнительная настройка сети Docker. Для первого запуска проще использовать вариант `go run ./cmd/webapp-lab1-go`.

---

## Настройки подключения к базе данных

Backend получает настройки PostgreSQL из переменных окружения. Если переменные не указаны, используются значения по умолчанию.

| Переменная | Значение по умолчанию | Назначение |
| --- | --- | --- |
| `POSTGRES_HOST` | `127.0.0.1` | Адрес PostgreSQL |
| `POSTGRES_PORT` | `5433` | Порт PostgreSQL |
| `POSTGRES_USER` | `postgres` | Имя пользователя базы данных |
| `POSTGRES_PASSWORD` | `postgres` | Пароль пользователя базы данных |
| `POSTGRES_DB` | `webapp_lab2` | Название базы данных |
| `POSTGRES_SSLMODE` | `disable` | Использование SSL для соединения |

---

## Как открыть Adminer

Adminer позволяет посмотреть таблицы базы данных в браузере.

После запуска `docker compose up -d` откройте:

```text
http://localhost:8081
```

Для входа используйте:

| Поле | Значение |
| --- | --- |
| Движок | `PostgreSQL` |
| Сервер | `postgres` |
| Пользователь | `postgres` |
| Пароль | `postgres` |
| База данных | `webapp_lab2` |

---

## Основные API-запросы

Базовый адрес API:

```text
http://localhost:8080/api
```

### Пользователи

| Метод | Адрес | Назначение |
| --- | --- | --- |
| `POST` | `/users/register` | Зарегистрировать пользователя |
| `POST` | `/users/login` | Выполнить вход |
| `POST` | `/users/logout` | Выполнить выход |

### Рейсы

| Метод | Адрес | Назначение |
| --- | --- | --- |
| `GET` | `/flights` | Получить список рейсов |
| `GET` | `/flights/{id}` | Получить выбранный рейс и его пассажиров |

### Заявки

| Метод | Адрес | Назначение |
| --- | --- | --- |
| `GET` | `/crossings/cart` | Получить текущую заявку и число пассажиров |
| `GET` | `/crossings` | Получить список заявок |
| `GET` | `/crossings/{id}` | Получить выбранную заявку |
| `PUT` | `/crossings/{id}` | Изменить результат проверки |
| `DELETE` | `/crossings/{id}` | Логически удалить заявку |
| `PUT` | `/crossings/{id}/complete` | Завершить заявку выполнением |
| `PUT` | `/crossings/{id}/reject` | Завершить заявку отказом |

### Пассажиры в заявке

| Метод | Адрес | Назначение |
| --- | --- | --- |
| `POST` | `/crossing-passengers` | Добавить пассажира в текущую заявку |
| `PUT` | `/crossing-passengers` | Изменить решение по пассажиру |
| `DELETE` | `/crossing-passengers` | Удалить пассажира из заявки |

---

## Примеры запросов

### Выполнить вход

```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"login":"operator1","password":"test_hash_1"}'
```

### Получить список рейсов

```bash
curl http://localhost:8080/api/flights
```

### Получить текущую заявку

```bash
curl http://localhost:8080/api/crossings/cart
```

---

## Команды Docker Compose

| Команда | Что делает |
| --- | --- |
| `docker compose up -d` | Запускает PostgreSQL и Adminer в фоне |
| `docker compose down` | Останавливает PostgreSQL и Adminer |
| `docker compose logs postgres` | Показывает сообщения PostgreSQL |
| `docker compose logs adminer` | Показывает сообщения Adminer |
| `docker compose ps` | Показывает состояние контейнеров |

---

## Возможные проблемы

| Проблема | Что проверить |
| --- | --- |
| Backend не запускается и пишет об ошибке подключения к PostgreSQL | Запущен ли `docker compose up -d`; свободен ли порт `5433` |
| Не открывается Adminer | Запущен ли контейнер `adminer`; свободен ли порт `8081` |
| Не открывается backend | Свободен ли порт `8080`; нет ли уже запущенного старого контейнера |
| После изменения Go-кода Docker всё ещё отдаёт старый ответ | Пересоберите образ: `docker build --no-cache -t passport-control-backend .` |
| Frontend открывается, но запросы завершаются ошибкой | Запущен ли backend на `http://localhost:8080` |

---

## Важное замечание для учебной версии

В текущей реализации HTML-часть проекта использует cookie-авторизацию. REST API для SPA-клиента содержит отдельную учебную логику текущего пользователя. Перед использованием проекта вне лабораторной работы механизм авторизации API необходимо доработать.

---

## Автор

**Макаров Дмитрий, ИС-23**
