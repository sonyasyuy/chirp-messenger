# chirp-messenger
Репозиторий социальной сети на Go с полным стеком

## Проект соцсеть Chirp
События (например, MessageSent) публикуются в Kafka. Оттуда их забирают сервис уведомлений (worker pool, DLQ) и индексатор поиска, который пишет в Elasticsearch.

## Технологии по областям
Язык и основа. Go, Go modules, дженерики, context, log/slog: весь код сервисов, таймауты во всех вызовах.

Архитектура. DDD, чистая архитектура, CQRS, Transactional Outbox, Saga. Ограниченные контексты Identity, Chats и Messaging; агрегаты Chat и User; доменное событие MessageSent; outbox для надёжной публикации событий; saga при удалении пользователя.

Внешний API. websocket, HTTP, REST, OpenAPI 3, oapi-codegen, chi, JSON. Регистрация, чаты и история в gateway. Спецификация — источник истины, код генерируется из неё.

Реальное время. WebSocket (coder/websocket): доставка новых сообщений и онлайн-статусов.

Внутреннее взаимодействие. gRPC, Protocol Buffers, buf, interceptors, deadlines, mTLS. Вызовы от gateway к сервисам, бинарная сериализация вместо JSON.

Валидация. go-playground/validator и value objects: проверка входящих запросов и инвариантов домена.

PostgreSQL. pgx, sqlc, goose. Из теории: MVCC, уровни изоляции, FOR UPDATE SKIP LOCKED, индексы, партиционирование. Хранит пользователей, чаты, участников и outbox.

Cassandra. gocql. Из теории: partition key, TTL, уровни консистентности, компакция, tombstones. Хранит историю сообщений по ключу (chat_id, время).

Redis. Онлайн-статусы, кэш профилей, rate limiting.

Брокер сообщений. Kafka или NATS; consumer groups, at-least-once, DLQ. Через него событие MessageSent доходит до уведомлений и поиска.

Файлы. MinIO (S3) и presigned URLs для вложений.

Поиск. Elasticsearch или OpenSearch: полнотекстовый поиск по сообщениям.

Конкурентность. Горутины, каналы, sync, atomic, errgroup, semaphore, sync.Pool, worker pool, fan-out/fan-in. Где используется:
- WebSocket-хаб рассылает сообщения участникам чата;
- сообщения пишутся в Cassandra пачками;
- воркеры обрабатывают outbox и уведомления;
- онлайн-статусы хранятся в шардированной map.

Надёжность. Idempotency key, retry с backoff и jitter, circuit breaker (gobreaker), rate limiting, graceful shutdown. Защищают от дублей сообщений и от падения соседних сервисов.

Безопасность. JWT, refresh-токены, OAuth2/OIDC (Keycloak), bcrypt/argon2, OWASP Top 10, Vault или sops. Аутентификация, хранение паролей и секретов, защита от XSS в сообщениях.

Тестирование. testing, testify, mockery, table-driven тесты, fuzzing, testcontainers-go, go test -race, goleak. Юнит-тесты домена, интеграционные тесты с настоящими БД, поиск гонок и утечек горутин.

Нагрузочное тестирование. k6 для HTTP и WebSocket, ghz для gRPC, vegeta для постоянного RPS. Смотрим метрики p50, p95, p99.

Бенчмарки БД. testing.B, benchstat, pgbench, cassandra-stress или NoSQLBench, EXPLAIN ANALYZE, pg_stat_statements. Сравниваем пакетную и поштучную вставку, размеры пула соединений, уровни консистентности.

Профилирование. pprof, go tool trace, escape analysis: узкие места по CPU, памяти и блокировкам.

Наблюдаемость.
Prometheus, Grafana, OpenTelemetry, Jaeger, Loki или ELK: метрики, трейсы, логи.

Контейнеры и сеть. Docker (multi-stage сборки), Docker Compose, Nginx или Envoy. Весь стек запускается локально.

Деплой. Kubernetes (kind или minikube), Helm, HPA, readiness и liveness пробы.

Git и CI. rebase -i, cherry-pick, bisect, trunk-based или Git flow, conventional commits, pre-commit хуки, GitHub Actions, golangci-lint, Makefile.

Теория параллельно с проектом:
- внутренности Go: планировщик GMP, сборщик мусора, устройство слайсов, мап, каналов и интерфейсов;
- распределённые системы: CAP/PACELC, consistent hashing;
- сеть: TCP, HTTP/2, TLS, DNS;
- Linux;
- system design и алгоритмы.

## Этапы разработки
1. Монолит с DDD на PostgreSQL: пользователи, чаты, JWT, REST по OpenAPI, Docker Compose, миграции, тесты, CI.
2. **Сообщения и реальное время:** Cassandra, WebSocket-хаб, пакетная запись, worker pool, -race.
3. **Разделение на сервисы:** gRPC, Kafka, outbox, идемпотентность, retry, circuit breaker.
4. **Новые функции:** MinIO, Elasticsearch, Redis, Nginx.
5. **Наблюдаемость:** Prometheus, Grafana, OpenTelemetry, Jaeger, Loki, pprof.
6. **Нагрузка и бенчмарки:** k6, ghz, pgbench, cassandra-stress; ADR с цифрами до и после оптимизаций.
7. **Деплой:** Kubernetes, Helm, HPA, Vault, mTLS.