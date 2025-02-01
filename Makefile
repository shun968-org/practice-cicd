start:
	docker compose up
stop:
	docker compose down
clean:
	docker compose down --volumes --remove-orphans
utest:
	go test -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
