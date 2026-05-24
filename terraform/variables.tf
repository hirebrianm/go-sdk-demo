variable "aws_region" {
  default = "us-east-2"
}

variable "app_name" {
  default = "go-sdk-demo"
}

variable "instance_type" {
  default = "t3.micro"
}

variable "container_image" {
  description = "Docker image to run on EC2"
  default     = "335667361856.dkr.ecr.us-east-2.amazonaws.com/go-sdk-demo:latest"
}

variable "container_port" {
  default = 8080
}