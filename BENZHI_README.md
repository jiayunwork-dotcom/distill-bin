# distill-bin — Go 二元精馏捷径核算与 McCabe-Thiele 评级 HTTP/CLI 服务（Fenske/Underwood/Gilliland）

distill-bin 给定进料组成与馏出/釜残目标，计算最小回流、最小理论板数，并在给定回流下步进操作线得到理论板数。提供 CLI（rate / gilliland / stage）与 HTTP API（/api/rate、/api/gilliland、/api/stage），纯标准库。

## 构建 / 运行 / 测试

```text
go build ./...
go run . rate example/benzene.json
go run . serve -addr :8080
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh distill-bin linux/arm64
./build_benzhi_docker.sh distill-bin linux/amd64
docker run -it distill-bin:latest
```
