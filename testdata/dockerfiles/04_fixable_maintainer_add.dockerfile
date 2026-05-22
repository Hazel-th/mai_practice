FROM alpine:3.19
MAINTAINER team@example.com
ADD README.md /tmp/
CMD ["/bin/sh", "-c", "echo ok"]
