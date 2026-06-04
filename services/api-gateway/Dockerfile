FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/api-gateway ./cmd/api-gateway
RUN go build -o /out/api-gateway ./cmd/api-gateway

FROM alpine:3.20
COPY --from=build /out/api-gateway /usr/local/bin/api-gateway
EXPOSE 8000
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8000/health >/dev/null
CMD ["api-gateway"]

