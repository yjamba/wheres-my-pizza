max-concurrent=50
port=3000

build:
	go build -o restaurant-system ./cmd/main.go

run-order:
	go run ./cmd/main.go --mode=order-service --port=${port} --max-concurrent=${max-concurrent}

run-tracking:
	$(eval port := 3002)
	go run ./cmd/main.go --mode=tracking-service --port=${port}

run-notification:
	go run ./cmd/main.go --mode=notification-subscriber
