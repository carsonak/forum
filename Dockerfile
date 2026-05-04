FROM golang:alpine AS build

# RUN apt-get update \
# && apt-get install -y --no-install-recommends libsqlite3-dev gcc \
# && rm -rf /var/lib/apt/lists/*
RUN apk add --update gcc musl-dev

WORKDIR /app
COPY . .

# CGO required for github.com/mattn/go-sqlite3
# RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /forum-server ./cmd
RUN go build -o /forum-server ./cmd

FROM alpine:latest

# RUN apt-get update \
# 	&& apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 \
# 	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /forum-server ./forum-server
COPY --from=build /app/internal/database/schema.sql ./internal/database/schema.sql
COPY --from=build /app/templates ./templates
COPY --from=build /app/static ./static
RUN mkdir -p uploads

# ENV GODEBUG=netdns=go
EXPOSE 8080
CMD ["./forum-server"]
