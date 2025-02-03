start:
	docker compose up
stop:
	docker compose down
clean:
	docker compose down --volumes --remove-orphans
utest:
	go test -shuffle=on ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
doc:
	@echo "open : http://localhost:6060/pkg/github.com/shun968/practice_cicd/"
	godoc -http=:6060
install:
	go install golang.org/x/tools/cmd/godoc@latest
	brew install golangci-lint
lint:
	golangci-lint run --config=.golangci.yml ./...
