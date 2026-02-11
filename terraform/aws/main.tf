variable "region" {
  description = "The region in which the resources will be created."
  default     = "ap-northeast-1"
}

variable "service_account_email" {
  description = "The service account email for GCP."
}

terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6"
    }
  }
}

provider "aws" {
  region = var.region
  default_tags {
    tags = {
      provisioner = "terraform"
      environment = "development"
    }
  }
}

resource "aws_s3vectors_vector_bucket" "enterprise_search_vector_bucket" {
  vector_bucket_name = "enterprise-search-vector-bucket"
}

resource "aws_s3vectors_index" "devin_index" {
  index_name         = "devin-index"
  vector_bucket_name = aws_s3vectors_vector_bucket.enterprise_search_vector_bucket.vector_bucket_name

  data_type       = "float32"
  dimension       = 3072
  distance_metric = "cosine"
}

resource "aws_iam_role" "service_account_role" {
  name = "enterprise-search-s3vectors-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Federated = "accounts.google.com"
        }
        Action = "sts:AssumeRoleWithWebIdentity"
        Condition = {
          StringEquals = {
            "accounts.google.com:oaud"  = "enterprise-search-vector-bucket"
            "accounts.google.com:email" = var.service_account_email
          }
        }
      }
    ]
  })
}

resource "aws_iam_role_policy" "service_account_s3vectors_policy" {
  name = "enterprise-search-s3vectors-policy"
  role = aws_iam_role.service_account_role.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "s3vectors:PutVectors",
          "s3vectors:QueryVectors",
          "s3vectors:DeleteVectors",
          "sts:GetCallerIdentity"
        ]
        Resource = "*"
      }
    ]
  })
}
