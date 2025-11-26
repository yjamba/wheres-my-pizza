max-concurrent=50
port=3000

run-order:
	go run ./cmd/main.go --mode=order-service --port=${port} --max-concurrent=${max-concurrent}

run-tracking:
	$(eval port := 3002)
	go run ./cmd/main.go --mode=tracking-service --port=${port}

run-notification:
	go run ./cmd/main.go --mode=notification-service
