FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/location-service ./cmd/location-service
RUN go build -o /out/location-service ./cmd/location-service

FROM alpine:3.20
COPY --from=build /out/location-service /usr/local/bin/location-service
EXPOSE 8003
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8003/health >/dev/null
CMD ["location-service"]

