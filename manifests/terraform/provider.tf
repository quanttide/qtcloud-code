# ============================================================
# provider（qtcloud-code 服务端）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带 provider 相关资源）。
#
# 运行时数据全在对象存储（store 驱动 oss，桶 qtcloud-code-provider）：
# 代码库、交付物与文件不进镜像、不进二进制，改数据不发版、不重启。
# 当前骨架不调用 qtcloud-pi，未挂 VPC；接入 assistant 与 pi 时再按
# quanttide-work 的做法读取 quanttide-platform 状态并挂入系统级 VPC。
# ============================================================

resource "alicloud_oss_bucket" "provider" {
  bucket = var.oss_data_bucket

  tags = {
    project     = var.project
    environment = var.environment
  }
}

resource "alicloud_oss_bucket_acl" "provider" {
  bucket = alicloud_oss_bucket.provider.bucket
  acl    = "private"
}

# 系统级 VPC 与安全组由 quanttide-platform 管理；provider 挂到同一 VPC 才能访问
# qtcloud-pi 的 FC 内网 HTTP 触发器。
data "terraform_remote_state" "platform" {
  backend = "oss"

  config = {
    bucket = "quanttide-terraform-state"
    key    = "quanttide-platform/terraform.tfstate"
    region = var.region
  }
}

module "provider" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-fc-service?ref=aliyun-fc-service/v0.2.1"

  name        = local.app_name_prefix
  description = "qtcloud-code 服务端（代码生产域 API 与代码对话，数据落 OSS）"
  image       = var.image
  port        = 8080
  cpu         = 0.5
  memory_size = 512
  timeout     = var.fc_timeout
  region      = var.region
  project     = var.project
  environment = var.environment

  vpc_id            = data.terraform_remote_state.platform.outputs.vpc_id
  vswitch_ids       = [data.terraform_remote_state.platform.outputs.vswitch_id]
  security_group_id = data.terraform_remote_state.platform.outputs.security_group_id

  environment_variables = {
    LISTEN_ADDR                        = ":8080"
    QTCLOUD_CODE_STORE_DRIVER          = "oss"
    QTCLOUD_CODE_STORE_PATH            = alicloud_oss_bucket.provider.bucket
    QTCLOUD_CODE_OSS_ENDPOINT          = var.oss_endpoint
    QTCLOUD_CODE_OSS_ACCESS_KEY_ID     = var.oss_access_key_id
    QTCLOUD_CODE_OSS_ACCESS_KEY_SECRET = var.oss_access_key_secret
    QTCLOUD_CODE_AUTH_JWKS_URL         = var.auth_jwks_url
    QTCLOUD_PI_BASE_URL                = var.pi_base_url
    QTCLOUD_CODE_RUNNER_BASE_URL       = var.runner_base_url
  }
}

output "provider_bucket" {
  description = "provider 的持久化桶（store 驱动 oss 的桶名）"
  value       = alicloud_oss_bucket.provider.bucket
}

output "fc_http_url" {
  description = "provider 的 FC HTTP 触发器公网地址（系统级 API 网关接入前的直连入口）"
  value       = module.provider.http_url != "" ? module.provider.http_url : "尚未创建"
}
