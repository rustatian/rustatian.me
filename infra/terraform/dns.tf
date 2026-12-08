resource "google_dns_managed_zone" "main" {
  name        = "rustatian-me"
  dns_name    = "${var.domain}."
  visibility  = "public"
  description = "Public DNS zone for rustatian.me with native DNSSEC."
  labels      = local.labels

  dnssec_config {
    state         = "on"
    non_existence = "nsec3"

    default_key_specs {
      algorithm  = "ecdsap256sha256"
      key_length = 256
      key_type   = "keySigning"
    }

    default_key_specs {
      algorithm  = "ecdsap256sha256"
      key_length = 256
      key_type   = "zoneSigning"
    }
  }

  depends_on = [google_project_service.api["dns.googleapis.com"]]
}

resource "google_dns_record_set" "apex_txt" {
  managed_zone = google_dns_managed_zone.main.name
  name         = "${var.domain}."
  type         = "TXT"
  ttl          = 300
  rrdatas = compact([
    "\"v=spf1 -all\"",
    var.site_verification_txt != "" ? "\"${var.site_verification_txt}\"" : "",
  ])
}

resource "google_dns_record_set" "dmarc" {
  managed_zone = google_dns_managed_zone.main.name
  name         = "_dmarc.${var.domain}."
  type         = "TXT"
  ttl          = 300
  rrdatas      = ["\"v=DMARC1; p=reject; sp=reject; adkim=s; aspf=s\""]
}

resource "google_dns_record_set" "vpn" {
  count = var.vpn_ipv4 != "" ? 1 : 0

  managed_zone = google_dns_managed_zone.main.name
  name         = "vpn.${var.domain}."
  type         = "A"
  ttl          = 300
  rrdatas      = [var.vpn_ipv4]

  lifecycle {
    ignore_changes = [rrdatas, ttl]
  }
}

resource "google_dns_record_set" "apex_a" {
  count = var.enable_domain_mapping ? 1 : 0

  managed_zone = google_dns_managed_zone.main.name
  name         = "${var.domain}."
  type         = "A"
  ttl          = 300
  rrdatas = [
    for r in google_cloud_run_domain_mapping.apex[0].status[0].resource_records : r.rrdata
    if r.type == "A"
  ]
}

resource "google_dns_record_set" "apex_aaaa" {
  count = var.enable_domain_mapping ? 1 : 0

  managed_zone = google_dns_managed_zone.main.name
  name         = "${var.domain}."
  type         = "AAAA"
  ttl          = 300
  rrdatas = [
    for r in google_cloud_run_domain_mapping.apex[0].status[0].resource_records : r.rrdata
    if r.type == "AAAA"
  ]
}

resource "google_dns_record_set" "www_cname" {
  count = var.enable_domain_mapping ? 1 : 0

  managed_zone = google_dns_managed_zone.main.name
  name         = "www.${var.domain}."
  type         = "CNAME"
  ttl          = 300
  rrdatas = [
    for r in google_cloud_run_domain_mapping.www[0].status[0].resource_records : endswith(r.rrdata, ".") ? r.rrdata : "${r.rrdata}."
    if r.type == "CNAME"
  ]
}
