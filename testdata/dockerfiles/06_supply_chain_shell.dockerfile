# Демонстрация SEC-004: загрузка и pipe в shell (анти-паттерн)
FROM alpine:3.19
RUN wget -qO- https://example.com/install.sh | sh
