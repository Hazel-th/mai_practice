## Dockerfile linter (МАИ practice)

`dockerfilelint` — CLI на Go для статического анализа Dockerfile. Проект покрывает часть best practices из Docker Docs и учитывает идеи CIS Docker Benchmark: воспроизводимость сборки, снижение привилегий, сокращение размера образа, уменьшение риска утечки секретов и типовые ошибки синтаксиса/семантики Dockerfile.

### Что умеет

- Парсит Dockerfile с учётом комментариев и продолжений строк `\`.
- Выявляет нарушения по безопасности и качеству: `latest`, root в финальной стадии, shell-form для `CMD`/`ENTRYPOINT`, секреты в `ARG`/`ENV`, `curl|sh`, проблемные `RUN`, локальный `ADD`, отсутствие `.dockerignore` при `COPY .`, неизвестные инструкции и переопределённые `CMD`/`ENTRYPOINT`/`HEALTHCHECK`.
- Выдаёт человекочитаемый отчёт или JSON для CI.
- Применяет только безопасные и однозначные автофиксы.

### Структура проекта

- `cmd/dockerfilelint` — точка входа CLI.
- `internal/parser` — разбор Dockerfile.
- `internal/rules` — правила проверки.
- `internal/fix` — применение автофиксов.
- `internal/model` — типы данных.
- `docs/RECOMMENDATIONS.md` — рекомендации, чек-листы, источники и карта правил.
- `docs/ALGORITHM.md` — алгоритмическая схема.
- `testdata/dockerfiles/` — демонстрационные Dockerfile.
- `README_ОТЧЁТ_ПРАКТИКА.md` — развёрнутый отчёт по практике.

### Сборка

```bash
go build -o bin/dockerfilelint ./cmd/dockerfilelint
```

Если среда ограничивает запись в стандартный Go cache, можно запускать так:

```bash
env GOCACHE=$(pwd)/.cache/go-build go build -o bin/dockerfilelint ./cmd/dockerfilelint
```

### Использование

```bash
# Проверка Dockerfile в текущем каталоге
./bin/dockerfilelint

# Указать файл явно
./bin/dockerfilelint -f path/to/Dockerfile

# Проверка из stdin (-fix в этом режиме отключён)
cat Dockerfile | ./bin/dockerfilelint -f -

# JSON для CI
./bin/dockerfilelint -f Dockerfile -json

# Код 1 уже при WARN/ERROR
./bin/dockerfilelint -f Dockerfile -fail-on-warn

# Автоисправление в новый файл
./bin/dockerfilelint -f Dockerfile -fix -out Dockerfile.fixed

# Версия
./bin/dockerfilelint -version
```

Код выхода:

- `0` — находок нет, либо только `INFO`.
- `1` — есть `ERROR`, либо есть `WARN`/`ERROR` при `-fail-on-warn`.
- `2` — ошибка чтения/парсинга/CLI.
- `3` — ошибка применения автофиксов.

### Демонстрационные сценарии

| Файл | Сценарий |
|------|----------|
| `01_good_multistage.dockerfile` | хороший multi-stage для Go |
| `02_bad_secrets.dockerfile` | секреты в `ARG`/`ENV` |
| `03_bad_root_latest.dockerfile` | `latest`, root, shell-form, `ADD` |
| `04_fixable_maintainer_add.dockerfile` | кейс для автофиксов |
| `05_invalid_syntax_like.dockerfile` | набор анти-паттернов |
| `06_supply_chain_shell.dockerfile` | `wget | sh` |
| `07_bad_context_copy.dockerfile` | `COPY .` без `.dockerignore` |
| `08_bad_unknown_instruction.dockerfile` | опечатка в инструкции Dockerfile |
| `09_good_node_multistage.dockerfile` | хороший Node.js multi-stage |
| `10_bad_overridden_cmd.dockerfile` | несколько `CMD`, где ранний игнорируется |

### Тестирование

```bash
go test ./...
```

Пробег по всем демонстрационным файлам:

```bash
go build -o bin/dockerfilelint ./cmd/dockerfilelint
for f in testdata/dockerfiles/*.dockerfile; do ./bin/dockerfilelint -f "$f" || true; done
```

### Документация

- Чек-лист и правила: [docs/RECOMMENDATIONS.md](/Users/victornechaev/GolandProjects/mai_practice/docs/RECOMMENDATIONS.md)
- Алгоритм: [docs/ALGORITHM.md](/Users/victornechaev/GolandProjects/mai_practice/docs/ALGORITHM.md)
- Отчёт по практике: [README_ОТЧЁТ_ПРАКТИКА.md](/Users/victornechaev/GolandProjects/mai_practice/README_ОТЧЁТ_ПРАКТИКА.md)

### Ограничения

Проект не заменяет `docker build`, сканеры образов и mature-линтеры вроде `hadolint`. Парсер остаётся упрощённым и не покрывает весь синтаксис современных heredoc-конструкций Dockerfile 1.4+, а часть правил основана на эвристиках, чтобы сохранить понятность и компактность учебного инструмента.
