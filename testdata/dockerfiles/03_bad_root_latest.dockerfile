FROM ubuntu:latest
RUN apt-get update && apt-get install -y curl
WORKDIR /
ADD local.txt /app/file.txt
CMD curl example.com
