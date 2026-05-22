# Рекомендации и чек-лист по Dockerfile

Документ систематизирует практики, которые проект `dockerfilelint` проверяет автоматически. Основа: официальные Docker Docs и ориентиры CIS Docker Benchmark для контейнерной безопасности.

## Ключевые источники

- [Docker Docs: Building best practices](https://docs.docker.com/build/building/best-practices/)
- [Docker Docs: Dockerfile reference](https://docs.docker.com/reference/builder)
- [Docker Docs: Multi-stage builds](https://docs.docker.com/build/building/multi-stage/)
- [Docker Docs: Build secrets](https://docs.docker.com/build/building/secrets/)
- [Docker Docs: Build context and .dockerignore](https://docs.docker.com/build/building/context/)
- [CIS Docker Benchmark](https://www.cisecurity.org/benchmark/docker)

## Короткий чек-лист для разработчика

- Использовать доверенный и по возможности минимальный базовый образ.
- Не использовать `:latest` для production-сборок.
- Предпочитать pinned tag или digest.
- Разделять build- и runtime-стадии через multi-stage.
- Не оставлять финальный контейнер под `root`, если это не требуется явно.
- Не передавать секреты через `ARG` и `ENV`.
- Не загружать удалённые скрипты через `curl|sh` или `wget|sh`.
- Для локальных файлов использовать `COPY`, а не `ADD`.
- При `COPY .` обязательно иметь `.dockerignore`.
- Для `CMD` и `ENTRYPOINT` предпочитать exec-form.
- Не дублировать `CMD`, `ENTRYPOINT` и `HEALTHCHECK` в одной стадии.
- Для Debian/Ubuntu объединять `apt-get update` и `install` в одном `RUN`, а после установки чистить `/var/lib/apt/lists/*`.
- Для Alpine использовать `apk add --no-cache`.
- Использовать `WORKDIR` вместо `cd` в `RUN`.
- Для долгоживущих сервисов добавлять `HEALTHCHECK`.
- Избегать опечаток и неизвестных инструкций Dockerfile.

## Чек-лист для DevOps / code review

- Есть ли у проекта воспроизводимая стратегия обновления базового образа.
- Не тянет ли Dockerfile лишний build context: `.git`, `.env`, `node_modules`, артефакты сборки.
- Не остались ли build toolchains в финальном образе.
- Согласован ли `USER` с правами на рабочую директорию и скопированные файлы.
- Корректно ли обрабатываются сигналы завершения процесса через exec-form.
- Не «перебивается» ли более ранний `CMD`/`ENTRYPOINT` поздней инструкцией.
- Не используются ли автофиксы там, где нужна ручная оценка риска.

## Практики и обоснование

| Практика | Зачем |
|----------|-------|
| Явный тег или digest в `FROM` | Делает сборку воспроизводимой и управляемой |
| Multi-stage | Уменьшает runtime-образ и поверхность атаки |
| Non-root `USER` в финальной стадии | Снижает ущерб при компрометации процесса |
| Exec-form для `CMD`/`ENTRYPOINT` | Улучшает работу PID 1 и доставку сигналов |
| `.dockerignore` рядом с `COPY .` | Уменьшает контекст и риск утечки секретов |
| `COPY` вместо локального `ADD` | Делает поведение образа предсказуемее |
| Build secrets вместо `ARG`/`ENV` | Не записывает чувствительные данные в историю слоёв |
| Очистка APT-кэша и `apk --no-cache` | Сокращает размер образа |
| `HEALTHCHECK` для сервиса | Помогает оркестратору перезапускать «зависшие» контейнеры |
| Один эффективный `CMD`/`ENTRYPOINT` | Исключает скрытое переопределение поведения |

## Соответствие правилам линтера

| ID | Что проверяется | Автофикс |
|----|-----------------|----------|
| `DOC-001` | отсутствует `FROM` | нет |
| `PARSE-001` | неизвестная инструкция Dockerfile | нет |
| `FROM-001` | нет явного тега/digest | нет |
| `FROM-002` | используется `:latest` | нет |
| `FROM-004` | `scratch` требует осознанного использования | нет |
| `FROM-005` | возможен multi-stage | нет |
| `META-001` | `MAINTAINER` устарел | да |
| `ADD-001` | локальный `ADD` лучше заменить на `COPY` | да |
| `ADD-002` | `ADD` по URL | нет |
| `CTX-001` | `COPY .`/`ADD .` без `.dockerignore` | нет |
| `CMD-001` | shell-form `CMD` | нет |
| `CMD-002` | более ранний `CMD` переопределён | нет |
| `ENTRY-001` | shell-form `ENTRYPOINT` | нет |
| `ENTRY-002` | более ранний `ENTRYPOINT` переопределён | нет |
| `RUN-001` | APT lists не очищены | нет |
| `RUN-002` | `apt-get update` не объединён с install | нет |
| `RUN-003` | `apk add` без `--no-cache` | нет |
| `RUN-004` | `cd` внутри `RUN` | нет |
| `RUN-005` | интерактивный `apt install` | нет |
| `SEC-001` | секрет в `ARG`/`ENV` | нет |
| `SEC-003` | подозрительные креды в `RUN` | нет |
| `SEC-004` | `curl|sh` / `wget|sh` | нет |
| `USER-001` | root в финальной стадии | нет |
| `HC-001` | сервис без `HEALTHCHECK` | нет |
| `HC-002` | более ранний `HEALTHCHECK` переопределён | нет |
| `VOL-001` | анонимный `VOLUME` | нет |
| `WD-001` | `WORKDIR /` вместо выделенной директории | нет |
| `SHELL-001` | кастомный `SHELL` требует обоснования | нет |

## Что не автоматизируется полностью

- Выбор «правильного» базового образа по CVE-профилю.
- Проверка содержимого удалённых артефактов и их подписи.
- Runtime-настройки контейнера: capabilities, seccomp, read-only root filesystem, rootless engine.
- Полное соответствие CIS Docker Benchmark: проект проверяет только ту часть, которую можно уверенно вывести из Dockerfile.
