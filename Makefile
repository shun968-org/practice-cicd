start:
	docker compose up
stop:
	docker compose down
clean:
	docker compose down --volumes --remove-orphans
