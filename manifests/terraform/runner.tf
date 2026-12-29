# ============================================================
# runner（编程云运行环境，run.code.cloud.quanttide.com）
#
# 运行环境：FC 3.0 容器函数 qtcloud-code-runner-prod + 自定义域名（HTTPS）；
# 记录存储：私有 OSS 桶 qtcloud-code-runner（QTCLOUD_CODE_STORE_DRIVER=oss）。
# 内容来源：Provider 内部只读接口，经公网网关 + 服务账号 client_credentials
# 换取的身份云服务令牌（scope code:provider）访问。
#
# 部署链路（.github/workflows/deploy-runner.yml）：
#   runner/* tag → Actions（go vet/test + 构建镜像推 ACR）→ terraform apply -target → 回读 /healthz
#
# 证书：run.code.cloud.quanttide.com 是四层子域，泛域名 *.cloud.quanttide.com 不覆盖；
# 由 acme.sh 单域名证书上传到 CAS，自定义域名按 certificate_id 引用（私钥不进 state）。
# 续期：acme.sh 重新签发后上传 CAS 得新 CertId，更新 QTCLOUD_CODE_RUNNER_CERT_ID 变量再 apply。
# ============================================================

data "alicloud_account" "current" {}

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

resource "alicloud_fcv3_custom_domain" "runner" {
  custom_domain_name = var.runner_custom_domain
  protocol           = "HTTP,HTTPS"
  certificate_id     = var.runner_certificate_id

  route_config {
    routes {
      function_name = module.runner.function_name
      path          = "/*"
      qualifier     = "LATEST"
      methods       = ["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"]
    }
  }

  tls_config {
    min_version = "TLSv1.2"
  }
}

resource "alicloud_alidns_record" "runner" {
  domain_name = "quanttide.com"
  rr          = "run.code.cloud"
  type        = "CNAME"
  value       = "${data.alicloud_account.current.id}.${var.region}.fc.aliyuncs.com"
  ttl         = 600
}

output "runner_bucket" {
  description = "runner 记录存储的私有桶"
  value       = alicloud_oss_bucket.runner.bucket
}

output "runner_custom_domain" {
  description = "runner 自定义域名（发布与预览入口）"
  value       = "https://${alicloud_fcv3_custom_domain.runner.custom_domain_name}"
}

output "runner_trigger_url" {
  description = "runner 的 FC HTTP 触发器地址"
  value       = module.runner.http_url != "" ? module.runner.http_url : "尚未创建"
}
