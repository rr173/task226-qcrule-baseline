基于 Go 实现的医学检验室质控规则漂移 Web 项目，一款后端服务，按当前生效质控规则计算均值方差漂移、给出设备漂移或试剂更换等归因并发布审计快照。

# BENZHI_README - 评测说明（task226-qcrule 医学检验室质控规则漂移服务）

## 业务域
医学检验质量工程师登记检验项目与控制品批次，每日接收质控结果和仪器事件，
服务应用当前生效的质控规则计算均值/方差漂移并生成原因候选，工程师可确认规则例外、
冻结一段质控结论并发布审计快照。属专业监测分析后端，**非 OA/任务/待办/考勤类**。

## 标准命令
```
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...
go run ./cmd/qcrule --smoke-test        # 端到端自检 + 重启恢复验证
go run ./cmd/qcrule --addr :8080 --db qcrule.db   # 长驻 HTTP 服务
```

## Docker 双架构
```
bash build_benzhi_docker.sh qcrule-benzhi linux/amd64
bash build_benzhi_docker.sh qcrule-benzhi linux/arm64
docker run --rm qcrule-benzhi --smoke-test
```
双架构 `--smoke-test` 均 exit 0 视为通过（由 `scripts/docker_baseline_validation.py` 统一验证）。

## API 入口（前缀 /api）
- GET  /api/projects | POST /api/projects | GET /api/projects/{id} | POST /api/projects/{id}/seal
- GET  /api/projects/by-code?code=
- POST /api/batches | GET /api/batches?project_id= | GET /api/batches/{id} | GET /api/batches/by-serial?project_id=&serial_no=
- POST /api/results | GET /api/results/?project_id= | POST /api/instrument-events | GET /api/instrument-events/?project_id=
- GET  /api/rules?project_id= | GET /api/rules/by-id?id= | POST /api/rules | POST /api/rules/publish
- POST /api/drift | GET /api/drift?project_id= | GET /api/drift/by-id?id=
- POST /api/reviews | GET /api/reviews?project_id=
- POST /api/snapshots | GET /api/snapshots?project_id=
- GET  /api/stats?project_id= | GET /api/health

## --smoke-test 契约
不启动长驻服务；真实创建项目/控制批/规则/结果/事件，跑漂移分析、复核、冻结，
关闭并重开数据库验证持久化与重启恢复，最后以 0 退出码结束。Docker CMD 固定为
`["--smoke-test"]`，脚本只传该 flag 不附加路径参数。
