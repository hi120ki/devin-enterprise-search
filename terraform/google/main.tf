variable "region" {
  description = "The region in which the resources will be created."
  default     = "asia-northeast1"
}

variable "project_id" {
  description = "The project ID in which the resources will be created."
}

variable "project_number" {
  description = "The project number in which the resources will be created."
}

terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = "~> 7"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

provider "google-beta" {
  project = var.project_id
  region  = var.region
}

resource "google_service_account" "enterprise_search_job_runner" {
  account_id   = "enterprise-search-job-runner"
  display_name = "Enterprise Search Job Runner Service Account"
}
