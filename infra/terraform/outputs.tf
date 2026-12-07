output "artifact_registry_repository" {
  description = "Full Artifact Registry repository URI for container images."
  value       = google_artifact_registry_repository.app.registry_uri
}

output "cloud_run_service_url" {
  description = "Default run.app URL of the Cloud Run site service."
  value       = google_cloud_run_v2_service.site.uri
}

output "deploy_service_account_email" {
  description = "Email of the service account used by GitHub Actions deploys."
  value       = google_service_account.deploy.email
}

output "dns_name_servers" {
  description = "Authoritative Cloud DNS name servers for the rustatian.me zone."
  value       = google_dns_managed_zone.main.name_servers
}

output "workload_identity_provider" {
  description = "Workload Identity Provider resource name for GitHub Actions OIDC."
  value       = google_iam_workload_identity_pool_provider.github.name
}
