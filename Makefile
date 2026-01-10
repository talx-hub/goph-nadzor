.PHONY: run
run-kafka:
	docker-compose -f ./docker/docker-compose.yaml up -d

.PHONY: down
down:
	docker-compose -f ./docker/docker-compose.yaml down

.PHONY: produce-messages
produce-messages:
	docker run -it --rm \
	--network=kraft-net \
	--mount type=bind,source=$$(pwd)/ksqldb/messages.jsonl,target=/files/messages.jsonl \
	confluentinc/cp-kafka:7.8.0 \
	sh -c 'kafka-console-producer --bootstrap-server kafka-0:9092 \
		--topic messages \
		< /files/messages.jsonl'
