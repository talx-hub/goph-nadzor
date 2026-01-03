.PHONY: run
run-kafka:
	docker-compose -f ./docker/docker-compose.yaml up -d

.PHONY: down
down:
	docker-compose -f ./docker/docker-compose.yaml down

.PHONY: create-topics
create-topics:
	docker exec -it kafka-kraft-0 \
		/opt/kafka/bin/kafka-topics.sh \
			--create \
			--topic messages \
			--bootstrap-server localhost:9092 \
			--partitions 3 \
			--replication-factor 2 \
			--config min.insync.replicas=2

	docker exec -it kafka-kraft-0 \
		/opt/kafka/bin/kafka-topics.sh \
			--create \
			--topic users_blocked \
			--bootstrap-server localhost:9092 \
			--partitions 3 \
			--replication-factor 2 \
			--config min.insync.replicas=2

	docker exec -it kafka-kraft-0 \
		/opt/kafka/bin/kafka-topics.sh \
			--create \
			--topic messages_filtered \
			--bootstrap-server localhost:9092 \
			--partitions 3 \
			--replication-factor 2 \
			--config min.insync.replicas=2
