output "redis_addr" {
  value = "localhost:${var.redis_port}"
}

output "kafka_addr" {
  value = "localhost:${var.kafka_port}"
}
