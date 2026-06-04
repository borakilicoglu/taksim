FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/matching-service ./cmd/matching-service
RUN go build -o /out/matching-service ./cmd/matching-service

FROM alpine:3.20
COPY --from=build /out/matching-service /usr/local/bin/matching-service
EXPOSE 8004
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8004/health >/dev/null
CMD ["matching-service"]

