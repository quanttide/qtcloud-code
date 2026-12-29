# ============================================================
# runner（编程云运行环境，run.code.cloud.quanttide.com）
#
# 运行环境：FC 3.0 容器函数 qtcloud-code-runner-prod + HTTP 触发器；
# 公网入口：CDN 加速域名 run.code.cloud.quanttide.com 回源到 FC HTTP 触发器
#          （FC 自定义域名要求域名已备案到阿里云账号，当前 quanttide.com 不满足，
#          故改用 CDN 挂 FC 触发器；源站 Host 指向触发器域名，缓存统一关闭回源）。
# 记录存储：私有 OSS 桶 qtcloud-code-runner（QTCLOUD_CODE_STORE_DRIVER=oss）。
# 内容来源：Provider 内部只读接口，经公网网关 + 服务账号 client_credentials
# 换取的身份云服务令牌（scope code:provider）访问。
#
# 部署链路（.github/workflows/deploy-runner.yml）：
#   runner/* tag → Actions（go vet/test + 构建镜像推 ACR）→ terraform apply -target → 回读 /healthz
#
# 证书：run.code.cloud.quanttide.com 是四层子域，泛域名 *.cloud.quanttide.com 不覆盖；
# 由 acme.sh 单域名证书签发，续期绑定脚本 ~/.acme.sh/deploy-cdn-cert-code-cloud-run.sh
# 调 SetCdnDomainSSLCertificate 绑定到 CDN。
# ============================================================

resource "alicloud_oss_bucket" "runner" {
  bucket = var.runner_bucket_name

  tags = {
    project     = var.project
    environment = var.environment
    app         = "qtcloud-code-runner"
  }
}

resource "alicloud_oss_bucket_acl" "runner" {
  bucket = alicloud_oss_bucket.runner.bucket
  acl    = "private"
}

module "runner" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-fc-service?ref=aliyun-fc-service/v0.2.1"

  name        = "${var.project}-runner-${var.environment}"
  description = "qtcloud-code 运行环境（草稿/发布快照静态服务与记录 CRUD）"
  image       = var.runner_image
  port        = 8090
  cpu         = 0.5
  memory_size = 512
  timeout     = var.runner_fc_timeout
  region      = var.region
  project     = var.project
  environment = var.environment

  environment_variables = {
    LISTEN_ADDR                           = ":8090"
    QTCLOUD_CODE_STORE_DRIVER             = "oss"
    QTCLOUD_CODE_STORE_PATH               = alicloud_oss_bucket.runner.bucket
    QTCLOUD_CODE_OSS_ENDPOINT             = var.oss_endpoint
    QTCLOUD_CODE_OSS_ACCESS_KEY_ID        = var.oss_access_key_id
    QTCLOUD_CODE_OSS_ACCESS_KEY_SECRET    = var.oss_access_key_secret
    QTCLOUD_CODE_PROVIDER_BASE_URL        = var.runner_provider_base_url
    QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS = "30"
    QTCLOUD_CODE_AUTH_CLIENT_ID           = var.runner_auth_client_id
    QTCLOUD_CODE_AUTH_CLIENT_SECRET       = var.runner_auth_client_secret
  }
}

# FC HTTP 触发器的公网域名（https://<fn>-<hash>.<region>.fcapp.run）
locals {
  runner_trigger_host = replace(replace(replace(module.runner.http_url, "https://", ""), "http://", ""), "/", "")
}

resource "alicloud_cdn_domain_new" "runner" {
  domain_name = var.runner_custom_domain
  cdn_type    = "web"
  scope       = "global"

  sources {
    type     = "domain"
    content  = local.runner_trigger_host
    port     = 443
    priority = 20
  }
}

# FC HTTP 触发器按 Host 路由，CDN 回源必须把 Host 设为触发器域名（而非加速域名）。
resource "alicloud_cdn_domain_config" "runner_origin_host" {
  domain_name   = alicloud_cdn_domain_new.runner.domain_name
  function_name = "set_req_host_header"

  function_args {
    arg_name  = "domain_name"
    arg_value = local.runner_trigger_host
  }
}

# 运行环境既要服务草稿也要抛记录 API：CDN 只作入口与 HTTPS，缓存统一关闭（ttl=0），
# 不按源站 Cache-Control 缓存，避免草稿与发布快照被边缘节点滞留。
resource "alicloud_cdn_domain_config" "runner_no_cache" {
  domain_name   = alicloud_cdn_domain_new.runner.domain_name
  function_name = "path_based_ttl_set"

  function_args {
    arg_name  = "path"
    arg_value = "/"
  }
  function_args {
    arg_name  = "weight"
    arg_value = "1"
  }
  function_args {
    arg_name  = "ttl"
    arg_value = "0"
  }
  function_args {
    arg_name  = "swift_origin_cache_high"
    arg_value = "off"
  }
  function_args {
    arg_name  = "swift_no_cache_low"
    arg_value = "off"
  }
  function_args {
    arg_name  = "force_revalidate"
    arg_value = "off"
  }
}

resource "alicloud_cdn_domain_config" "runner_https_force" {
  domain_name   = alicloud_cdn_domain_new.runner.domain_name
  function_name = "https_force"

  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

resource "alicloud_alidns_record" "runner" {
  domain_name = "quanttide.com"
  rr          = "run.code.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.runner.cname
  ttl         = 600
}

output "runner_bucket" {
  description = "runner 记录存储的私有桶"
  value       = alicloud_oss_bucket.runner.bucket
}

output "runner_custom_domain" {
  description = "runner 自定义域名（发布与预览入口）"
  value       = "https://${alicloud_cdn_domain_new.runner.domain_name}"
}

output "runner_trigger_url" {
  description = "runner 的 FC HTTP 触发器地址"
  value       = module.runner.http_url != "" ? module.runner.http_url : "尚未创建"
}
