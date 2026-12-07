terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ""
    }
  }
}

resource "aws_instance" "example" {
  ami           = "ami-123"
  instance_type = "t2.micro"
}
