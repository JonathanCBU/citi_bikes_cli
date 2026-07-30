resource "docker_image" "redis" {
  name = "redis:7.4"
}

resource "docker_container" "redis" {
  name  = "bcli-redis"
  image = docker_image.redis.image_id

  networks_advanced {
    name = docker_network.bcli.name
  }

  ports {
    internal = var.redis_port
    external = var.redis_port
  }
}
