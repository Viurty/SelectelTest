# loglint

`loglint` — Go-линтер для проверки качества лог-сообщений в `log/slog` и `go.uber.org/zap`.

## Что проверяет

1. Сообщение начинается со строчной буквы.
2. Сообщение содержит только английские буквы и пробелы.
3. Любые спецсимволы запрещены (включая пунктуацию), эмодзи запрещены.
4. Возможные чувствительные данные:
   - по ключевым словам в тексте,
   - по конкатенации с переменной, имя которой похоже на чувствительную.

## Поддерживаемые логгеры

- `log/slog`
- `go.uber.org/zap` (`Logger` и `SugaredLogger`)

## Требования

- Go `1.24+`

## Быстрый старт

### Минимальный сценарий

```bash
go test ./...
go run ./cmd/loglint ./...
```

Если нужен бинарник для повторных запусков:

```bash
go build -o ./bin/loglint ./cmd/loglint
./bin/loglint ./...
```

Те же действия через `Makefile` 

```bash
make test
make run-loglint
make ci
```

## Настройка sensitive keywords

Список чувствительных ключевых слов единый для:

- проверки текста сообщения,
- проверки конкатенации с переменными.

Для проверки имён переменных ключи нормализуются: приводятся к lowercase, символы `_` и `-` удаляются.

### Standalone

```bash
go run ./cmd/loglint --sensitive-keywords=password,token,api_key ./...
```

## Интеграция с golangci-lint (module plugin)

Используются файлы:

- `.custom-gcl.yml` — сборка кастомного `golangci-lint`.
- `golangci.example.yml` — запуск `loglint` в составе `golangci-lint`.
- `pkg/golangci/plugin.go` — регистрация плагина.

### 1) Установить `golangci-lint`

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### 2) Собрать кастомный бинарник

```bash
golangci-lint custom
```

По умолчанию будет создан `./custom-gcl`.

### 3) Запустить линт с плагином

```bash
./custom-gcl run -c golangci.example.yml ./...
```

### 4) Через Makefile

```bash
make build-custom-gcl
make run-custom-gcl
```

### Настройка ключевых слов в `golangci-lint`

```yaml
linters:
  settings:
    custom:
      loglint:
        settings:
          sensitive-keywords:
            - password
            - token
            - api_key
```

## Примеры диагностик

- `log message should start with a lowercase letter`
- `log message should contain only English letters and spaces, found invalid character: ...`
- `log message should not contain special characters: ...`
- `log message should not contain emoji`
- `log message may contain sensitive data (keyword: "token")`
- `log message concatenates potentially sensitive variable "password"`

## Статистика анализов

Ниже результаты локальных прогонов `loglint` на нескольких проектах.

| Проект | Команда | Количество замечаний |
|---|---|---|
| `github.com/Viurty/SelectelTest` | `./bin/loglint ./...` | `0` |
| `github.com/uber-go/zap` | `./bin/loglint ./...` | `55` |
| `github.com/samber/slog-multi` | `./bin/loglint ./...` | `0` |

## Структура проекта

- `cmd/loglint/main.go` — standalone entrypoint.
- `pkg/analyzer/analyzer.go` — AST-анализ вызовов логгеров.
- `pkg/analyzer/checks.go` — правила проверки сообщений и sensitive keywords.
- `pkg/golangci/plugin.go` — module plugin для `golangci-lint`.
- `pkg/analyzer/*_test.go` — unit и integration тесты.
- `pkg/analyzer/testdata/` — сценарии для `analysistest`.

## CI

Workflow: `.github/workflows/ci.yml`.

Шаги:

1. `go test ./...`
2. `make ci`
