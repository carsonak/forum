# forum/backend — CGO required for github.com/mattn/go-sqlite3
FROM golang:1.22-bookworm AS build

RUN apt-get update \
	&& apt-get install -y --no-install-recommends libsqlite3-dev gcc \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /forum-server ./cmd

FROM debian:bookworm-slim

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /forum-server /usr/local/bin/forum-server
COPY --from=build /src/internal/database/schema.sql ./internal/database/schema.sql
COPY --from=build /src/templates ./templates
COPY --from=build /src/static ./static
RUN mkdir -p uploads

ENV GODEBUG=netdns=go
EXPOSE 8080
CMD ["forum-server"]
