variable "alert_email" {
  description = "Optional email address for Cloud Monitoring alerts and billing budget notifications."
  type        = string
  default     = ""
}

variable "billing_account" {
  description = "Cloud Billing account ID linked to the project for monthly budget alerts."
  type        = string
  default     = "01D972-69650B-05A959"
}

variable "container_image" {
  description = "Initial Artifact Registry container image used when creating the Cloud Run service."
  type        = string
  default     = "europe-west4-docker.pkg.dev/rustatian-me/site/app:latest"
}

variable "domain" {
  description = "Canonical apex domain hosted on Cloud Run and Cloud DNS."
  type        = string
  default     = "rustatian.me"
}

variable "enable_domain_mapping" {
  description = "Enable Cloud Run domain mappings and apex/www DNS records after Google Search Console verification."
  type        = bool
  default     = false
}

variable "github_repository" {
  description = "GitHub repository allowed to deploy via Workload Identity Federation."
  type        = string
  default     = "rustatian/rustatian.me"
}

variable "github_repository_id" {
  description = "Immutable GitHub numeric repository ID enforced by the Workload Identity Federation condition."
  type        = string
  default     = "975464248"
}

variable "monthly_budget_pln" {
  description = "Monthly GCP billing budget cap in PLN for project rustatian-me."
  type        = number
  default     = 50

  validation {
    condition     = var.monthly_budget_pln > 0
    error_message = "monthly_budget_pln must be greater than zero."
  }
}

variable "project_id" {
  description = "Target GCP project ID for rustatian.me."
  type        = string
  default     = "rustatian-me"
}

variable "region" {
  description = "Primary GCP region for Cloud Run and Artifact Registry."
  type        = string
  default     = "europe-west4"
}

variable "site_verification_txt" {
  description = "Optional Google Search Console TXT verification token added to the apex zone."
  type        = string
  default     = ""
}

variable "vpn_ipv4" {
  description = "Initial IPv4 address for vpn.rustatian.me updated dynamically by homelab dyndns."
  type        = string
  default     = "217.97.104.73"
}
