resource "docker_image" "kafka" {
  name = "apache/kafka:3.8.0"
}

resource "docker_container" "kafka" {
  name  = "bcli-kafka"
  image = docker_image.kafka.image_id

  networks_advanced {
    name = docker_network.bcli.name
  }

  ports {
    internal = 9092
    external = var.kafka_port
  }

  env = [
    # --- KRaft (no Zookeeper) ---
    "KAFKA_NODE_ID=1",
    "KAFKA_PROCESS_ROLES=broker,controller",
    "KAFKA_CONTROLLER_QUORUM_VOTERS=1@localhost:9093",

    # --- Listeners ---
    # PLAINTEXT: what clients (your Go poller) connect to.
    # CONTROLLER: KRaft's internal consensus traffic.
    "KAFKA_LISTENERS=PLAINTEXT://0.0.0.0:9092,CONTROLLER://0.0.0.0:9093",
    "KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://localhost:${var.kafka_port}",
    "KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT",
    "KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER",
    "KAFKA_INTER_BROKER_LISTENER_NAME=PLAINTEXT",

    # --- Single-node cluster settings ---
    "KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR=1",
    "KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR=1",
    "KAFKA_TRANSACTION_STATE_LOG_MIN_ISR=1",
  ]
}
