variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "site_bucket_name" {
  description = "site 部署的 OSS 桶名（与 deploy-site.yml 保持一致）"
  type        = string
  default     = "qtcloud-code-site"
}

variable "site_cdn_domain" {
  description = "site CDN 加速域名"
  type        = string
  default     = "code.cloud.quanttide.com"
}

variable "lite_bucket_name" {
  description = "lite 部署的 OSS 桶名（与 deploy-lite.yml 保持一致）"
  type        = string
  default     = "qtcloud-code-lite"
}

variable "studio_bucket_name" {
  description = "studio 部署的 OSS 桶名（与 deploy-studio.yml 保持一致）"
  type        = string
  default     = "qtcloud-code-studio"
}

variable "studio_cdn_domain" {
  description = "studio CDN 加速域名"
  type        = string
  default     = "studio.code.cloud.quanttide.com"
}

variable "lite_cdn_domain" {
  description = "lite CDN 加速域名"
  type        = string
  default     = "lite.code.cloud.quanttide.com"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud-code"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

# ---- provider（FC 容器函数）----

variable "image" {
  description = "provider 的 FC 容器镜像（ACR 地址）。由 deploy-provider.yml 注入"
  type        = string
  default     = ""
}

variable "oss_data_bucket" {
  description = "provider 运行时持久化桶（私有，QTCLOUD_CODE_STORE_PATH）；命名规范 <应用>-provider"
  type        = string
  default     = "qtcloud-code-provider"
}

variable "oss_endpoint" {
  description = "阿里云 OSS Endpoint（QTCLOUD_CODE_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 运行时访问 OSS 的 AccessKey ID（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "oss_access_key_secret" {
  description = "provider 运行时访问 OSS 的 AccessKey Secret（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "auth_jwks_url" {
  description = "身份云 JWKS 地址（QTCLOUD_CODE_AUTH_JWKS_URL），用于验服务 JWT"
  type        = string
  default     = "https://api.quanttide.com/qtcloud-auth/jwks"
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 300
}

variable "pi_base_url" {
  description = "qtcloud-pi 服务内网基址（QTCLOUD_PI_BASE_URL，FC 内网 HTTP 触发器），为空时不启用 assistant 接口"
  type        = string
  default     = ""
}

variable "runner_base_url" {
  description = "runner 基址（QTCLOUD_CODE_RUNNER_BASE_URL，provider 的 run/publish 生成预览与访问链接）"
  type        = string
  default     = "https://run.code.cloud.quanttide.com"
}

# ---- runner（FC 容器函数 + 私有桶 + 自定义域名）----

variable "runner_image" {
  description = "runner 的 FC 容器镜像（ACR 地址）。由 deploy-runner.yml 注入"
  type        = string
  default     = ""
}

variable "runner_bucket_name" {
  description = "runner 记录存储私有桶名（QTCLOUD_CODE_STORE_PATH）"
  type        = string
  default     = "qtcloud-code-runner"
}

variable "runner_custom_domain" {
  description = "runner 自定义域名"
  type        = string
  default     = "run.code.cloud.quanttide.com"
}

variable "runner_certificate_id" {
  description = "runner 自定义域名 HTTPS 证书的 CAS CertId（acme.sh 签发后上传 CAS 得到）"
  type        = string
  default     = "29402780"
}

variable "runner_provider_base_url" {
  description = "runner 调用 Provider 内部只读接口的基址"
  type        = string
  default     = "https://api.quanttide.com/qtcloud-code"
}

variable "runner_auth_client_id" {
  description = "runner 换取身份云服务令牌的 OAuth 客户端 ID（scope code:provider）"
  type        = string
  default     = ""
}

variable "runner_auth_client_secret" {
  description = "runner 换取身份云服务令牌的 OAuth 客户端密钥（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "runner_fc_timeout" {
  description = "runner FC 函数超时（秒）"
  type        = number
  default     = 60
}
