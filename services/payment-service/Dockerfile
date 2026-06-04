FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/payment-service ./cmd/payment-service
RUN go build -o /out/payment-service ./cmd/payment-service

FROM alpine:3.20
COPY --from=build /out/payment-service /usr/local/bin/payment-service
EXPOSE 8005
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8005/health >/dev/null
CMD ["payment-service"]

