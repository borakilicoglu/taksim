FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/ride-service ./cmd/ride-service
RUN go build -o /out/ride-service ./cmd/ride-service

FROM alpine:3.20
COPY --from=build /out/ride-service /usr/local/bin/ride-service
EXPOSE 8002
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8002/health >/dev/null
CMD ["ride-service"]

