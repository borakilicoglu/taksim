SERVICES := api-gateway auth-service ride-service location-service matching-service payment-service notification-service

.PHONY: test
test:
	go test ./...

.PHONY: fmt
fmt:
	gofmt -w .

.PHONY: build
build:
	@for service in $(SERVICES); do \
		go build -o bin/$$service ./cmd/$$service; \
	done

.PHONY: compose-up
compose-up:
	docker compose up --build

.PHONY: compose-down
compose-down:
	docker compose down

.PHONY: simulate-100
simulate-100:
	go run ./cmd/simulator -drivers 100 -passengers 25

.PHONY: simulate-500
simulate-500:
	go run ./cmd/simulator -drivers 500 -passengers 100

.PHONY: simulate-1000
simulate-1000:
	go run ./cmd/simulator -drivers 1000 -passengers 200

