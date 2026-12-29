# qtcloud-code runner：多阶段构建，静态编译。
# 运行时从环境变量读取配置（LISTEN_ADDR、QTCLOUD_CODE_PROVIDER_*、QTCLOUD_CODE_STORE_*、QTCLOUD_CODE_OSS_*）。

FROM golang:1.26-alpine AS build

WORKDIR /src

ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/qtcloud-code-runner ./cmd/server

FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/qtcloud-code-runner /usr/local/bin/qtcloud-code-runner

USER app
EXPOSE 8090

CMD ["/usr/local/bin/qtcloud-code-runner"]
