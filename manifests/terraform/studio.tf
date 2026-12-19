# ============================================================
# studio（编程云工作台，studio.code.cloud.quanttide.com）
#
# 部署链路（.github/workflows/release-studio.yml）：
#   studio/* tag → Actions（flutter build web + ossutil cp）→ 本桶 → CDN
#
# 证书：studio.code.cloud.quanttide.com 是四层子域，*.cloud.quanttide.com 泛域名不覆盖，
# 须 acme.sh 单域名证书；续期绑定脚本 ~/.acme.sh/deploy-cdn-cert-code-cloud-studio.sh。
# ============================================================

resource "alicloud_oss_bucket" "studio" {
  bucket = var.studio_bucket_name
  acl    = "public-read"

  website {
    index_document = "index.html"
    error_document = "index.html"
  }

  tags = {
    App = "qtcloud-code-studio"
    Env = "production"
  }
}

resource "alicloud_oss_bucket_public_access_block" "studio" {
  bucket              = alicloud_oss_bucket.studio.bucket
  block_public_access = false
}

resource "alicloud_cdn_domain_new" "studio" {
  domain_name = var.studio_cdn_domain
  cdn_type    = "web"
  scope       = "global"

  sources {
    type     = "oss"
    content  = format("%s.%s", alicloud_oss_bucket.studio.bucket, alicloud_oss_bucket.studio.extranet_endpoint)
    port     = 80
    priority = 20
  }
}

resource "alicloud_cdn_domain_config" "studio_https_force" {
  domain_name   = alicloud_cdn_domain_new.studio.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

resource "alicloud_alidns_record" "studio" {
  domain_name = "quanttide.com"
  rr          = "studio.code.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.studio.cname
  ttl         = 600
}
