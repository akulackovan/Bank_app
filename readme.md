# Go Bank

В рамках проекта реализована REST API для банковского сервиса со следующими функциями:
* Регистрация пользователей с проверкой уникальности.
* Аутентификация пользователей.
* Создание банковских счетов и управление ими.
* Операции с картами: генерация, просмотр.
* Переводы между счетами и пополнение баланса.
* Кредитные операции: оформление кредита, график платежей.
* Аналитика финансовых операций.
* Интеграция с внешними сервисами:
    * Центральный банк РФ - для определения ключевой ставки;
    * SMTP - для отправки уведомлений по электронной почте.


## Технологии
* Go 1.26
* PostgreSQL 17
* Docker-compose
* Logrus

## Запуск

1. Клонирование репозитория:

```
git clone <repository-url>
cd bank_app
```

2. Установка зависимостей:

```
go mod download
```

3. Настройка переменных окружения

```
DATABASE_URL=user=postgres password=postgres dbname=bank_app host=localhost port=5432 sslmode=disable

SERVER_PORT=8081

JWT_SECRET=your-super-secret-key-change-this-in-production
JWT_EXPIRATION_HOURS=24

HMAC_SECRET=your-hmac-secret-key-change-me

BANK_RATE=4.0

SMTP_HOST=smtp.example.com
SMTP_USERNAME=noreply@example.com
SMTP_PASSWORD=strong_password

ENCRYPTION_KEY=01234567890123456789012345678901
```


4. Запуск базы данных
```
docker-compose up -d db
```


5. Запуск сервиса

```
go run cmd/api/main.go
```


## Использование API

### API Endpoints:

- POST /api/register - регистрация
- POST /api/login - вход
- GET /api/profile - профиль
- POST /api/accounts - создать счёт
- GET /api/accounts - список счетов
- POST /api/replenish - пополнить
- POST /api/payment - списать
- POST /api/transfer - перевод
- POST /api/cards - выпустить карту
- GET /api/cards - список карт
- POST /api/credits - взять кредит
- GET /api/credits - список кредитов
- GET /api/credits/{id}/schedule - график
- POST /api/credits/{id}/pay - оплатить часть кредита (оплачивается первый ближайший)
- GET /api/analytics - аналитика
- GET /api/accounts/{id}/predict - прогноз

## Эндпоинты

### Публичные (без токена)

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/register` | Регистрация пользователя |
| POST | `/login` | Вход, получение JWT токена |

### Защищённые (требуют токен)

#### Пользователи
| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/profile` | Получить профиль |

#### Счета
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/accounts` | Создать счёт |
| GET | `/accounts` | Получить все счета |

#### Карты
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/cards` | Выпустить карту |
| GET | `/cards` | Получить все карты |

#### Транзакции
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/replenish` | Пополнить счёт |
| POST | `/payment` | Списать со счёта |
| POST | `/transfer` | Перевод между счетами |
| GET | `/transactions` | История операций |

#### Кредиты
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/credits` | Оформить кредит |
| GET | `/credits` | Получить кредиты |
| GET | `/credits/{id}/schedule` | График платежей |
| POST | `/credits/{id}/pay` | Оплатить кредит |

#### Аналитика
| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/analytics` | Финансовая аналитика |
| GET | `/accounts/{id}/predict` | Прогноз баланса |

## Примеры запросов

### Регистрация

```
curl -X POST http://localhost:8081/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user123","password":"Password123","email":"user@example.com"}'
```

### Вход

```
curl -X POST http://localhost:8081/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"user123","password":"Password123"}'
```

### Создание счёта

```
curl -X POST http://localhost:8081/api/accounts \
  -H "Authorization: Bearer <token>"
```

### Пополнение

```
curl -X POST http://localhost:8081/api/replenish \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"<uuid>","amount":1000}'
```

### Перевод

```
curl -X POST http://localhost:8081/api/transfer \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":"<uuid>","to_account_id":"<uuid>","amount":500,"description":"test"}'
```

### Выпуск карты

```
curl -X POST http://localhost:8081/api/cards \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"<uuid>"}'
```

### Оформление кредита

```
curl -X POST http://localhost:8081/api/credits \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"<uuid>","amount":100000,"term_months":12}'
```

### График платежей по кредиту

```
curl -X GET http://localhost:8081/api/credits/{credit_id}/schedule \
  -H "Authorization: Bearer <token>"
```

### Аналитика

```
curl -X GET http://localhost:8081/api/analytics \
  -H "Authorization: Bearer <token>"
```

### Прогноз баланса

```
curl -X GET http://localhost:8081/api/accounts/{account_id}/predict \
  -H "Authorization: Bearer <token>"
```

## Структура проекта

```
├───cmd
│   └───api
├───internal
│   ├───app
│   ├───config
│   ├───handler
│   ├───logger
│   ├───middleware
│   ├───models
│   ├───repository
│   ├───response
│   ├───service
│   ├───util
│   └───validation
├───logs
└───migrations

```

## Безопасность
* Пароли хешируются с помощью bcrypt
* Данные карт шифруются (AES-256)
* JWT токены с истечением 24 часов
* HMAC для проверки целостности
* Проверка прав доступа к ресурсам