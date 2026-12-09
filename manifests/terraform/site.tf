# ============================================================
# site（编程云介绍页，code.cloud.quanttide.com）
#
# 部署链路（.github/workflows/deploy-site.yml）：
#   site/* tag → Actions（npm ci + vite build + ossutil cp）→ 本桶（静态网站托管）→ CDN
#
# 证书：code.cloud.quanttide.com 为单层子域，复用泛域名证书 *.cloud.quanttide.com
# （acme.sh 管理，续期绑定脚本 ~/.acme.sh/deploy-cdn-cert-quanttide-wildcard.sh）。
# ============================================================

resource "alicloud_oss_bucket" "site" {
  bucket = var.site_bucket_name
  acl    = "public-read"

  website {
    index_document = "index.html"
    error_document = "index.html"
  }

  tags = {
    App = "qtcloud-code-site"
    Env = "production"
  }
}

resource "alicloud_oss_bucket_public_access_block" "site" {
  bucket              = alicloud_oss_bucket.site.bucket
  block_public_access = false
}

resource "alicloud_cdn_domain_new" "site" {
  domain_name = var.site_cdn_domain
  cdn_type    = "web"
  scope       = "global"

  sources {
    type     = "oss"
    content  = format("%s.%s", alicloud_oss_bucket.site.bucket, alicloud_oss_bucket.site.extranet_endpoint)
    port     = 80
    priority = 20
  }
}

resource "alicloud_cdn_domain_config" "site_https_force" {
  domain_name   = alicloud_cdn_domain_new.site.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

resource "alicloud_alidns_record" "site" {
  domain_name = "quanttide.com"
  rr          = "code.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.site.cname
  ttl         = 600
}
