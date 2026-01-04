.PHONY: run
run-kafka:
	docker-compose -f ./docker/docker-compose.yaml up -d

.PHONY: down
down:
	docker-compose -f ./docker/docker-compose.yaml down

