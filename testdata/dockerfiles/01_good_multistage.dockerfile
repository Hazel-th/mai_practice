# Пример близкий к best practices: multi-stage, pinned tag, non-root, exec CMD, COPY
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app ./cmd/dockerfilelint

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/app /app/dockerfilelint
USER nonroot:nonroot
ENTRYPOINT ["/app/dockerfilelint"]
