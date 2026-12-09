# ============================================================
# lite（编程云只读展示站，lite.code.cloud.quanttide.com）
#
# 部署链路（.github/workflows/deploy-lite.yml）：
#   lite/* tag → Actions（npm ci + npm test + vite build + ossutil cp）→ 本桶 → CDN
#
# 证书：lite.code.cloud.quanttide.com 是四层子域，*.cloud.quanttide.com 泛域名不覆盖，
# 须 acme.sh 单域名证书；续期绑定脚本 ~/.acme.sh/deploy-cdn-cert-code-cloud-lite.sh。
# ============================================================

resource "alicloud_oss_bucket" "lite" {
  bucket = var.lite_bucket_name
  acl    = "public-read"

  website {
    index_document = "index.html"
    error_document = "index.html"
  }

  tags = {
    App = "qtcloud-code-lite"
    Env = "production"
  }
}

resource "alicloud_oss_bucket_public_access_block" "lite" {
  bucket              = alicloud_oss_bucket.lite.bucket
  block_public_access = false
}

resource "alicloud_cdn_domain_new" "lite" {
  domain_name = var.lite_cdn_domain
  cdn_type    = "web"
  scope       = "global"

  sources {
    type     = "oss"
    content  = format("%s.%s", alicloud_oss_bucket.lite.bucket, alicloud_oss_bucket.lite.extranet_endpoint)
    port     = 80
    priority = 20
  }
}

resource "alicloud_cdn_domain_config" "lite_https_force" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

resource "alicloud_alidns_record" "lite" {
  domain_name = "quanttide.com"
  rr          = "lite.code.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.lite.cname
  ttl         = 600
}
