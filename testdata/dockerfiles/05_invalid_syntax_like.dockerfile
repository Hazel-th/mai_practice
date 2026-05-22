# Не Dockerfile: смесь намеренно «сломанных» паттернов для демонстрации линтера
FROM python
MAINTAINER old style
RUN apt-get update
RUN cd /tmp && pwd
ENTRYPOINT python -m http.server
