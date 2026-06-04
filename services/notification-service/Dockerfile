FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/notification-service ./cmd/notification-service
RUN go build -o /out/notification-service ./cmd/notification-service

FROM alpine:3.20
COPY --from=build /out/notification-service /usr/local/bin/notification-service
EXPOSE 8006
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8006/health >/dev/null
CMD ["notification-service"]

