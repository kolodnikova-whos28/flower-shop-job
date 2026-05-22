Flower Shop API

https://img.shields.io/badge/Go-1.24-blue.svg
https://img.shields.io/badge/Gin-1.9.1-green.svg
https://img.shields.io/badge/PostgreSQL-16-blue.svg
https://img.shields.io/badge/Docker-Compose-blue.svg
https://img.shields.io/badge/Swagger-UI-orange.svg

REST API для управления цветочным магазином с полной аутентификацией, CRUD операциями, OAuth2 через Яндекс ID и автоматической документацией.
📋 Оглавление

    Возможности

    Технологии

    Быстрый старт

    API Эндпоинты

    Безопасность

    Структура проекта

    Разработка

    Тестирование

    License

🚀 Быстрый старт
Предварительные требования

    Docker и Docker Compose

    Git

    (Опционально) Go 1.24+ для локальной разработки

Установка и запуск

    Клонируйте репозиторий
    bash

    git clone https://github.com/yourusername/flower-shop.git
    cd flower-shop

    Настройте переменные окружения
    bash

    cp .env.example .env

    Отредактируйте .env файл, обязательно измените:

        JWT_ACCESS_SECRET и JWT_REFRESH_SECRET на свои секретные ключи

        YANDEX_CLIENT_ID и YANDEX_CLIENT_SECRET (если используете OAuth)

    Запустите приложение
    bash

    docker-compose up --build

    Проверьте работу

        API доступно: http://localhost:4200

        Swagger UI: http://localhost:4200/api/docs/index.html

        pgAdmin: http://localhost:5050 (email: admin@flower.com, password: admin)

Пример файла .env
env

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=student
DB_PASSWORD=student_secure_password
DB_NAME=wp_labs

# Application
PORT=4200
APP_ENV=development

# JWT Secrets (обязательно измените в production!)
JWT_ACCESS_SECRET=super_secret_access_key_change_in_prod
JWT_REFRESH_SECRET=super_secret_refresh_key_change_in_prod

# Yandex OAuth (опционально)
YANDEX_CLIENT_ID=your_yandex_client_id
YANDEX_CLIENT_SECRET=your_yandex_client_secret
YANDEX_REDIRECT_URI=http://localhost:4200/auth/oauth/yandex/callback

📡 API Эндпоинты
Аутентификация (/auth)
Метод	Эндпоинт	Описание	Требует авторизацию
POST	/auth/register	Регистрация нового пользователя	❌
POST	/auth/login	Вход в систему	❌
POST	/auth/refresh	Обновление JWT токенов	❌
GET	/auth/whoami	Получение профиля текущего пользователя	✅
POST	/auth/logout	Выход из текущей сессии	✅
POST	/auth/logout-all	Выход из всех сессий	✅
GET	/auth/oauth/yandex	OAuth вход через Яндекс	❌
GET	/auth/oauth/yandex/callback	Callback для OAuth	❌
Цветы (/flowers)
Метод	Эндпоинт	Описание	Параметры
GET	/flowers	Получение списка цветов	page (default: 1), limit (default: 10, max: 100)
GET	/flowers/:id	Получение цветка по ID	-
POST	/flowers	Создание нового цветка	-
PUT	/flowers/:id	Полное обновление цветка	-
PATCH	/flowers/:id	Частичное обновление цветка	-
DELETE	/flowers/:id	Удаление цветка (soft delete)	-
Примеры запросов
Регистрация
bash

curl -X POST http://localhost:4200/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'

Вход
bash

curl -X POST http://localhost:4200/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }' \
  -c cookies.txt

Создание цветка
bash

curl -X POST http://localhost:4200/flowers \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{
    "name": "Роза",
    "description": "Красная роза",
    "price": 299.99,
    "stock": 50
  }'

Получение списка цветов с пагинацией
bash

curl "http://localhost:4200/flowers?page=2&limit=20" \
  -b cookies.txt

🔒 Безопасность

    Пароли: Хешируются с использованием bcrypt с уникальной солью для каждого пользователя

    JWT токены:

        Access token (15 мин) - короткоживущий

        Refresh token (7 дней) - хранится в БД в хешированном виде

    Cookies: Токены передаются только через HttpOnly cookies

    OAuth2: Используется state параметр для защиты от CSRF

    Soft delete: Цветы не удаляются физически, а помечаются deleted_at

    SQL инъекции: GORM ORM автоматически экранирует параметры

📁 Структура проекта
text

flower-shop/
├── cmd/
│   └── main.go                 # Точка входа
├── config/
│   └── config.go               # Конфигурация приложения
├── database/
│   └── database.go             # Подключение к БД и миграции
├── docs/                       # Swagger документация
├── dto/                        # Data Transfer Objects
│   ├── auth.go
│   └── flower.go
├── handlers/                   # HTTP обработчики
│   ├── auth.go
│   └── flower.go
├── middleware/
│   └── auth.go                 # JWT аутентификация
├── migrations/                 # SQL миграции
│   ├── 000001_create_users_table.up.sql
│   ├── 000002_create_flowers_table.up.sql
│   ├── 000003_create_refresh_tokens_table.up.sql
│   └── 000004_create_oauth_states_table.up.sql
├── models/                     # GORM модели
│   ├── user.go
│   ├── flower.go
│   ├── refresh_token.go
│   └── oauth_state.go
├── services/                   # Бизнес-логика
│   ├── auth_service.go
│   └── flower_service.go
├── utils/                      # Вспомогательные функции
│   ├── crypto.go
│   ├── jwt.go
│   └── oauth.go
├── .env.example                # Пример переменных окружения
├── docker-compose.yml          # Docker Compose конфигурация
├── Dockerfile                  # Docker образ приложения
├── go.mod                      # Go модуль
├── go.sum                      # Зависимости
└── README.md                   # Документация

🧪 Тестирование
Запуск миграций вручную

Миграции запускаются автоматически при старте приложения. Для ручного управления:
bash

# Применить все миграции
docker exec flower_labs_app migrate -path /app/migrations -database "postgres://student:student_secure_password@postgres:5432/wp_labs?sslmode=disable" up

# Откатить последнюю миграцию
docker exec flower_labs_app migrate -path /app/migrations -database "postgres://student:student_secure_password@postgres:5432/wp_labs?sslmode=disable" down 1

# Проверить статус миграций
docker exec flower_labs_app migrate -path /app/migrations -database "postgres://student:student_secure_password@postgres:5432/wp_labs?sslmode=disable" version

Проверка работоспособности
bash

# Health check
curl http://localhost:4200/health

# Swagger документация
open http://localhost:4200/api/docs/index.html

🛠 Разработка
Локальная разработка (без Docker)

    Установите Go 1.24+

    Установите PostgreSQL 16 и создайте базу данных

    Установите swag:
    bash

    go install github.com/swaggo/swag/cmd/swag@latest

    Настройте .env файл

    Сгенерируйте Swagger документацию:
    bash

    swag init -g cmd/main.go -o docs

    Запустите приложение:
    bash

    go run cmd/main.go

Обновление документации

При изменении API необходимо обновить Swagger документацию:
bash

swag init -g cmd/main.go -o docs --parseDependency --parseInternal

Добавление новых миграций
bash

migrate create -ext sql -dir migrations -seq create_table_name

📝 Переменные окружения
Переменная	Описание	Значение по умолчанию
DB_HOST	Хост PostgreSQL	localhost
DB_PORT	Порт PostgreSQL	5432
DB_USER	Пользователь БД	student
DB_PASSWORD	Пароль БД	student_secure_password
DB_NAME	Имя БД	wp_labs
PORT	Порт приложения	4200
APP_ENV	Окружение (development/production)	development
JWT_ACCESS_SECRET	Секрет для access токенов	change_me_access
JWT_REFRESH_SECRET	Секрет для refresh токенов	change_me_refresh
JWT_ACCESS_EXPIRATION_MIN	Время жизни access токена (минуты)	15
JWT_REFRESH_EXPIRATION_DAYS	Время жизни refresh токена (дни)	7
YANDEX_CLIENT_ID	Яндекс OAuth Client ID	-
YANDEX_CLIENT_SECRET	Яндекс OAuth Client Secret	-
YANDEX_REDIRECT_URI	Redirect URI для OAuth	http://localhost:4200/auth/oauth/yandex/callback
