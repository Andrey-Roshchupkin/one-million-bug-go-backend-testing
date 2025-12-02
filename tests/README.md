# Тестовый фреймворк для бэкенда на Go

## 🧱 Архитектура (4 слоя)

```
[Test Scenarios]        ← Тесты, кейсы, сценарии
        ▲
        │
[Test Tools / DSL]      ← Фикстуры, генераторы, DSL, ассерты
        ▲
        │
[Test Infrastructure]   ← БД, контейнеры, моки, окружение
        ▲
        │
[Test Runner]           ← go test, конфигурация, parallelism
```

---

## 🧰 1. Test Runner Layer

### Рекомендации Go

- ✅ Использовать стандартный пакет `testing`
- ✅ Применять `t.Helper()`, `t.Cleanup()`
- ✅ Не создавать собственный тест-раннер
- ✅ Делать тесты параллельными где безопасно: `t.Parallel()`

### Конфигурация

- Управлять через переменные окружения (не `.env` напрямую)
- Общий хелпер: `LoadTestConfig(t *testing.T) Config`
- Структурированный лог (`zerolog`, `zap`) в stdout для `go test -v`

---

## 🛠️ 2. Test Infrastructure Layer

### Полный контроль через БД

**Для банковского домена критично:** тесты должны управлять БД полностью.

**Стек:**
- PostgreSQL (или версия из прода)
- **Testcontainers** для запуска:
  ```go
  postgres, err := testcontainers.GenericContainer(ctx, ...)
  ```
- Миграции через `migrate`, `goose` или встроенный мигратор

**Возможности:**
- Поднимать новую БД для каждого теста
- Или один контейнер + очистка через транзакции/фикстуры

### Управление транзакциями

Банковская специфика требует:
- Ручной старт транзакций
- Проверка блокировок (`SELECT FOR UPDATE`)
- Эмуляция deadlock-ситуаций
- Контроль изоляции (`READ COMMITTED`, `SERIALIZABLE`)

```go
func WithTx(t *testing.T, db *sql.DB, fn func(tx *sql.Tx)) {
    tx, err := db.Begin()
    defer tx.Rollback()
    fn(tx)
}
```

### Внешние сервисы

Для интеграций (платежи, AML, карты):
- `httpmock`, `httptest.Server`, gRPC fake servers
- Слой адаптеров: `/testinfra/fakescore`, `/testinfra/fakeaml`
- **Важно:** моки не должны ломать сценарную чистоту

---

## 🔧 3. Test Tools / DSL Layer

Сердце фреймворка — удобный API для работы с БД, генерации данных, фикстур.

### Структура

```
/testtools
   /dbfixtures      ← Фикстуры БД
   /generators      ← Генераторы данных
   /assertions      ← Специфичные ассерты
   /api             ← API-клиенты
   /bankdsl         ← Банковский DSL
```

### Data Fixtures + Builders

**Builder pattern** вместо SQL/YAML:

```go
customer := fixtures.NewCustomer().
    WithStatus("active").
    WithBalance(1500).
    Save(ctx, db)
```

### Генераторы данных

Для банковского тестирования:

```go
// testtools/generators/bank.go
func RandomCardNumber() string
func RandomIban(country string) string
func RandomCurrency() string
func Money(min, max int64) int64
```

### Банковский DSL

Выразительные сценарии:

```go
bank := NewBankDsl(db, api)

accountA := bank.Customer("Alice").Account("RUB")
accountB := bank.Customer("Bob").Account("RUB")

bank.Transfer(accountA, accountB, Money(500))

bank.AssertBalance(accountA, Money(500))
bank.AssertBalance(accountB, Money(1500))
```

### Assertions Layer

Go-команда рекомендует:
- ✅ Собственные light-weight ассерты
- ✅ Максимально специфичные проверки
- ❌ Избегать избыточного использования `testify/assert`

```go
func AssertBalance(t *testing.T, got, want int64) {
    t.Helper()
    if got != want {
        t.Fatalf("wrong balance: got %d, want %d", got, want)
    }
}
```

---

## 📚 4. Test Scenarios Layer

### Структура

```
/tests
   account_test.go
   transfer_test.go
   limits_test.go
   fraud_test.go
```

### Пример теста

```go
func TestTransferBasic(t *testing.T) {
    ctx := context.Background()
    env := testinfra.NewEnvironment(t) // DB + mocks

    bank := testtools.NewBankDSL(env.DB, env.API)

    alice := bank.CreateCustomer().WithBalance(1000)
    bob   := bank.CreateCustomer().WithBalance(500)

    err := bank.Transfer(ctx, alice, bob, 400)
    if err != nil {
        t.Fatal(err)
    }

    bank.AssertBalance(alice, 600)
    bank.AssertBalance(bob, 900)
}
```

---

## 🏦 5. Особенности банковского домена

### Инварианты (проверять в каждом тесте)

**Создать слой:** `testtools/invariants/`

**Инварианты:**
- ✅ Сумма активов и пассивов консистентна
- ✅ Нет «висячих» транзакций
- ✅ Балансы не отрицательные
- ✅ Итоги по счетам корректны
- ✅ Транзакции идемпотентны

```go
func AssertNoNegativeBalances(t *testing.T, db *sql.DB) {
    t.Helper()
    rows, err := db.Query(`SELECT id FROM accounts WHERE balance < 0`)
    if rows.Next() {
        t.Fatalf("found negative balance")
    }
}
```

Вызывать в `t.Cleanup()`.

---

## 🔄 6. Параллельное выполнение

### Рекомендации Go

- ✅ Каждый тест **самодостаточен**
- ✅ Параллельность только если:
  - Отдельные контейнеры
  - Уникальные базы
  - Фикстуры не зависят от глобального состояния

**В банке:** отдельные тесты поднимают **свою БД** или используют **транзакционные скоупы**.

---

## 📦 7. Структура проекта

```
/internal              ← Продакшн код
   /app
   /domain
   /infra

/testinfra             ← Инфраструктура тестов
   db.go
   containers.go
   mocks.go

/testtools             ← Инструменты тестов
   /fixtures
   /generators
   /assertions
   /bankdsl
   /invariants

/tests                 ← Тесты
   transfer_test.go
   accounts_test.go
   fraud_test.go
   limits_test.go

/client                ← Сгенерированный API-клиент
   /generate.go
   /apiclient
   /models
```

---

## 🧩 8. Рекомендации Go-команды

- ✅ Композиция вместо наследования
- ✅ Избегать глобальных переменных в тестах
- ✅ Тесты как обычный Go-код (никаких магических BDD-фреймворков)
- ✅ Минимизировать зависимость тестов друг от друга
- ✅ Не стесняться писать утилиты в `_test.go`
- ✅ Использовать `testing.TB` (общий интерфейс)

---

## 🧨 9. Преимущества такого фреймворка

- ✅ Полный контроль состояния БД (обязательно для банков)
- ✅ Сценарные тесты с высоким уровнем уверенности
- ✅ Уменьшение boilerplate
- ✅ Повышение читаемости
- ✅ Строгая детерминированность
- ✅ Легко добавлять новые кейсы: от простых переводов до AML/Fraud

---

## 📝 Текущая структура

```
tests/
├── client/              ← Генерация API-клиента из Swagger
│   ├── generate.go      ← Скрипт генерации из swagger.json
│   ├── apiclient/       ← Сгенерированный клиент (go-swagger)
│   └── models/          ← Модели данных
├── testinfra/           ← Инфраструктура тестов
│   ├── config.go        ← Конфигурация тестового окружения
│   ├── database.go      ← Управление БД (PostgreSQL)
│   ├── containers.go    ← Управление контейнерами (testcontainers)
│   ├── environment.go   ← Создание тестового окружения
│   └── schema_check.go  ← Проверка синхронизации схемы БД
├── testtools/           ← Инструменты тестов
│   ├── assertions.go    ← Специфичные ассерты
│   ├── money.go         ← Тип Money для работы с деньгами
│   └── queries.go       ← SQL-запросы для проверок
├── tests/               ← Тестовые сценарии
│   ├── integration/     ← Интеграционные тесты (по роутам)
│   │   ├── health_test.go
│   │   ├── users_test.go
│   │   ├── accounts_test.go
│   │   └── transactions_test.go
│   ├── e2e/             ← E2E тесты (полные сценарии)
│   │   ├── full_lifecycle_test.go
│   │   └── transaction_chain_test.go
│   ├── property/        ← Property-based тесты
│   │   ├── transactions_property_test.go
│   │   └── transaction_graphs_test.go
│   └── concurrent/      ← Конкурентные тесты
│       └── transactions_concurrent_test.go
└── cmd/
    └── testrunner/      ← Утилита для запуска тестов с саммари
        └── main.go
```

### Категории тестов

**Integration tests** (`tests/integration/`):
- Тестируют отдельные endpoints
- Проверяют happy path, error handling, edge cases
- Проверяют side effects в БД
- Пример: `TestCreateAccount_HappyPath`, `TestTransfer_ValidationErrors`

**E2E tests** (`tests/e2e/`):
- Тестируют полные пользовательские сценарии
- Проверяют взаимодействие нескольких endpoints
- Пример: `TestFullLifecycle_UserRegistrationToTransfer`, `TestTransactionChain_MultipleUsers`

**Property-based tests** (`tests/property/`):
- Генерируют случайные входные данные
- Проверяют инварианты (total balance constant, no negative balances)
- Пример: `TestTransfer_PropertyBalanceConsistency`, `TestTransfer_PropertyTransactionGraph`

**Concurrent tests** (`tests/concurrent/`):
- Тестируют конкурентное выполнение операций
- Проверяют race conditions и корректность при параллельных запросах
- Пример: `TestTransfer_ConcurrentTransfers`

---

## 🔄 Генерация API-клиента

**Клиент генерируется из Swagger документации** сервера (`server-fixed/docs/swagger.json` или `server-with-bug/docs/swagger.json`).

### Процесс генерации:

1. **Установить go-swagger:**
   ```bash
   go install github.com/go-swagger/go-swagger/cmd/swagger@latest
   ```

2. **Запустить генерацию:**
   ```bash
   cd tests/client
   SERVER_TYPE=fixed go run generate.go
   # или
   SERVER_TYPE=with-bug go run generate.go
   ```

3. **Результат:**
   - `client/apiclient/` — клиенты для всех endpoints
   - `client/models/` — модели запросов/ответов

### Использование в тестах:

```go
import "tests/client/apiclient"

cfg := apiclient.DefaultTransportConfig().WithHost("localhost:3000")
client := apiclient.New(cfg, nil)

// Использование клиента
params := health.NewGetHealthParams()
resp, err := client.Health.GetHealth(params)
```

**Преимущества:**
- ✅ Типобезопасность — все модели и методы генерируются автоматически
- ✅ Синхронизация с API — изменения в Swagger автоматически отражаются в клиенте
- ✅ Нет ручного кодирования — не нужно писать HTTP-клиенты вручную
- ✅ Поддержка всех endpoints — один клиент для всех роутов

---

## 🐳 Docker Deployment

### Build

```bash
cd tests
docker build -f Dockerfile -t bank-bug-tests ..
```

### Run

**Запуск всех тестов:**
```bash
docker run --rm \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/allure-results:/app/allure-results \
  --env-file .env \
  bank-bug-tests
```

**Запуск по категориям:**
```bash
# Только интеграционные тесты
docker run --rm \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/allure-results:/app/allure-results \
  --env-file .env \
  bank-bug-tests -integration

# Только E2E тесты
docker run --rm \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/allure-results:/app/allure-results \
  --env-file .env \
  bank-bug-tests -e2e

# Только property-based тесты
docker run --rm \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/allure-results:/app/allure-results \
  --env-file .env \
  bank-bug-tests -property

# Только конкурентные тесты
docker run --rm \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/allure-results:/app/allure-results \
  --env-file .env \
  bank-bug-tests -concurrent
```

**Примечание:** Создайте файл `.env` из `env.example` и установите `SERVER_TYPE=fixed` или `SERVER_TYPE=with-bug`

### View Allure Reports

После запуска тестов результаты сохраняются в `allure-results/`. Для просмотра отчетов:

```bash
allure serve allure-results
```

**Примечание:** Требуется установленный Allure CLI. Если не установлен:
- macOS: `brew install allure`
- Linux: следуйте [инструкциям](https://docs.qameta.io/allure/#_installing_a_commandline)
- Windows: скачайте с [официального сайта](https://github.com/allure-framework/allure2/releases)

### Run Linter

```bash
# Install golangci-lint if not already installed
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run
```

**Примечание:** Конфигурация линтера находится в `.golangci.yml`. Линтер проверяет:
- SQL-инъекции (gosec)
- Когнитивную сложность (gocognit, gocyclo)
- Обработку ошибок (errcheck)
- Статический анализ (staticcheck)
- И другие проверки качества кода

---

## 🧪 Testcontainers

Фреймворк **всегда использует testcontainers** для полной изоляции тестов. Каждый тест автоматически получает:
- Свою собственную PostgreSQL БД в контейнере
- Свой экземпляр сервера, подключенный к этой БД
- Автоматическую очистку после завершения теста

### Требования:

1. **Docker должен быть запущен** и доступен
2. **Docker socket** должен быть смонтирован в контейнер: `-v /var/run/docker.sock:/var/run/docker.sock`

### Как это работает:

```go
// testinfra/environment.go автоматически:
// 1. Создает изолированную PostgreSQL БД через testcontainers
// 2. Запускает сервер с параметрами БД от testcontainers
// 3. Очищает все ресурсы после завершения теста
```

### Преимущества:

- ✅ **Полная изоляция** — каждый тест получает чистую БД и свой сервер
- ✅ **Параллельность** — тесты могут выполняться параллельно без конфликтов
- ✅ **Автоматическая очистка** — контейнеры и серверы удаляются после теста
- ✅ **Реалистичность** — используются реальные образы PostgreSQL
- ✅ **Простота** — не требуется внешняя БД или предварительный запуск сервера

