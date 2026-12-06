# syntax=docker/dockerfile:1
FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/gowatch ./cmd/gowatch && mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=build --chown=nonroot:nonroot /out/gowatch /app/gowatch
COPY --from=build --chown=nonroot:nonroot /out/data /data
COPY --chown=nonroot:nonroot web/static /app/web/static
COPY --chown=nonroot:nonroot docs/openapi.yaml /app/docs/openapi.yaml
ENV GOWATCH_ADDR=127.0.0.1:8080 GOWATCH_DATABASE_PATH=/data/gowatch.db
VOLUME ["/data"]
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/gowatch"]