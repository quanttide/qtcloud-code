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

variable "lite_cdn_domain" {
  description = "lite CDN 加速域名"
  type        = string
  default     = "lite.code.cloud.quanttide.com"
}
