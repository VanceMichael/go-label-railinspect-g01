# BENZHI_README

这是一个基于 Go 实现的后端应用，用于承载 go-label-railinspect-g01 的业务处理、数据管理与运行维护。

## 项目说明

- 项目：VanceMichael/go-label-railinspect-g01
- 项目用途：RailInspect coordinates railway dynamic inspection from possession planning through measurement, exceedance review, rectification, and engineering release. Inspection planners register a mission for a bounded line section, track controllers allocate a time-limited possession window, and quality engineers review measurement evidence before a rectified section can be released.
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-79-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-79-arm64 linux/arm64
docker run -it benzhi-task-79-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-79-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/stream -run '^TestCanceledTelemetryPublishReleasesSubscriberLifecycle$' -count=1`
