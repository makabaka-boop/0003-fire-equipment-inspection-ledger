# 社区消防设施巡检台账服务（fire-equipment-inspection-ledger）

## 项目简介

本项目是一个面向社区物业安保、工程维修与消防管理人员的消防设施巡检台账服务。
采用前后端一体部署：Go 提供 REST API 并托管前端页面，SQLite 本地持久化，固定监听 8080。

核心能力：

- 消防设施建档、编辑、软删除与组合筛选分页；
- 按周期巡检，异常结论自动进入整改闭环；
- 整改单状态流转（待整改 → 整改中 → 待复检 → 已闭环），复检必填结论，不合格回退；
- 关键变更追加式审计日志（操作人、原因、JSON 快照）；
- 实时统计（待检、临期、待整改、已闭环）；
- CSV/JSON 台账导出、临期/逾期提醒、设施标签管理、后台定时扫描；
- 前端单页应用（web/index.html + app.js + style.css）。

## 标准构建 / 运行 / 测试命令

```bash
go build ./...      # 编译全部包
go run ./cmd/server # 启动服务（默认监听 :8080）
go test ./...       # 运行全部测试
```

启动后可访问：

- `GET /healthz` 健康检查
- `GET /` 前端页面
- `GET /api/...` 各类 REST API

## 镜像构建（评测专用）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/amd64   # x86 服务器/PC
./build_benzhi_docker.sh my-go-task linux/arm64   # Apple M 系列芯片 Mac
docker run -it my-go-task:latest                  # 进入容器
```

进入容器后可离线执行 `go build ./...`、`go test ./...` 等命令，无需联网。

## 常用环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| ADDR | `:8080` | 监听地址 |
| DB_PATH | `fire-ledger.db` | SQLite 数据库文件 |
| STATIC_DIR | `web` | 前端静态资源目录 |

## 冒烟测试

```bash
scripts/smoke_test.sh
```

脚本会构建二进制、以临时 SQLite 启动、等待 8080 并跑通「建设施 → 异常巡检 → 创建整改单 → 复检闭环 → 检查统计」全链路。
