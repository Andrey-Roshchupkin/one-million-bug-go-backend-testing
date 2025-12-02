# Архитектура проекта

## Структура проекта

```
server-fixed/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа приложения
├── config/
│   └── config.go                # Конфигурация приложения
├── internal/
│   ├── database/
│   │   └── database.go          # Инициализация БД
│   ├── handler/
│   │   ├── handler.go           # Регистрация роутов
│   │   ├── user_handler.go
│   │   ├── account_handler.go
│   │   ├── transaction_handler.go
│   │   ├── testdata_handler.go
│   │   ├── health_handler.go
│   │   └── helpers.go           # Вспомогательные функции
│   ├── middleware/
│   │   ├── logging.go           # Логирование запросов
│   │   └── recovery.go          # Обработка паник
│   ├── model/
│   │   ├── models.go            # Модели данных
│   │   └── errors.go            # Кастомные типы ошибок
│   ├── repository/
│   │   ├── repository.go      # Интерфейсы репозиториев
│   │   ├── user_repository.go
│   │   ├── account_repository.go
│   │   ├── card_repository.go
│   │   └── transaction_repository.go
│   └── service/
│       ├── service.go            # Интерфейсы сервисов
│       ├── user_service.go
│       ├── account_service.go
│       ├── transaction_service.go
│       └── testdata_service.go
└── docs/                         # Swagger документация
```

## Архитектурные слои

### 1. Handler Layer (HTTP)
- **Ответственность:** Валидация входных данных, форматирование ответов
- **Зависимости:** Service layer
- **Использование:** Context для таймаутов, обработка ошибок

### 2. Service Layer (Бизнес-логика)
- **Ответственность:** Бизнес-логика, координация между репозиториями
- **Зависимости:** Repository layer
- **Использование:** Context, структурированное логирование

### 3. Repository Layer (Доступ к данным)
- **Ответственность:** Абстракция доступа к БД
- **Зависимости:** Database
- **Использование:** Context для всех операций с БД

### 4. Model Layer
- **Ответственность:** Модели данных и кастомные ошибки
- **Зависимости:** Нет

## Паттерны проектирования

### 1. Dependency Injection
Все зависимости передаются через конструкторы:
```go
func NewUserService(repo *repository.Repository, logger *logrus.Logger) UserService
```

### 2. Repository Pattern
Абстракция доступа к данным через интерфейсы:
```go
type UserRepository interface {
    Create(ctx context.Context, username string) (int64, error)
    FindByID(ctx context.Context, userID int) (*model.User, error)
}
```

### 3. Service Layer Pattern
Бизнес-логика изолирована в service слое:
```go
type UserService interface {
    CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.CreateUserResponse, error)
}
```

## Обработка ошибок

Используются кастомные типы ошибок:
```go
var (
    ErrUserNotFound = errors.New("user not found")
    ErrUserExists   = errors.New("user already exists")
)
```

Ошибки оборачиваются с контекстом:
```go
return nil, fmt.Errorf("failed to create user: %w", err)
```

## Логирование

Структурированное логирование через logrus:
```go
logger.WithFields(logrus.Fields{
    "user_id": userID,
    "action": "create",
}).Info("Creating user")
```

## Graceful Shutdown

Сервер корректно завершает работу при получении сигналов:
- SIGINT (Ctrl+C)
- SIGTERM

## Конфигурация

Конфигурация загружается из переменных окружения:
- `PORT` - порт сервера
- `DB_PATH` - путь к БД
- `GENERATE_TEST_DATA` - генерация тестовых данных
- И другие...

## Запуск

```bash
# Сборка
go build ./cmd/server

# Запуск
./server

# С генерацией тестовых данных
GENERATE_TEST_DATA=true ./server
```

## Тестирование

Все слои изолированы через интерфейсы, что позволяет легко создавать моки для тестирования.

