FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/auth-service ./cmd/auth-service
RUN go build -o /out/auth-service ./cmd/auth-service

FROM alpine:3.20
COPY --from=build /out/auth-service /usr/local/bin/auth-service
EXPOSE 8001
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8001/health >/dev/null
CMD ["auth-service"]

