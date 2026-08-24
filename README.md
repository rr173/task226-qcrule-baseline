# task226-qcrule 医学检验室质控规则漂移服务

面向医学检验质量工程师的质控漂移分析后端。登记检验项目与控制品批次，接收每日质控结果
与仪器事件，应用当前生效的质控规则计算均值/方差漂移、生成原因候选（设备漂移/试剂更换/
规则版本改变），支持工程师复核确认与审计快照冻结。

## 业务闭环
1. 登记检验项目（启用/校准中/暂停/封存）。
2. 幂等登记控制批（待接收/有效/失控/替换），靶值均值与 SD。
3. 草稿并发布质控规则版本（显式生效时刻，Westgard 类 n_sigma 控制限）。
4. 每日上报质控结果（单位校验 + 序号幂等去重）与仪器事件（校准/维护/试剂更换）。
5. 漂移分析：计算窗口内均值/方差漂移，Z 分数，结合仪器事件推断原因候选。
6. 工程师复核确认原因，冻结审计快照（不可变，封存后禁止改写）。

## 关键不变量
- 同一项目内 (project_id, serial_no) 唯一，重复上报幂等。
- 同一项目仅一个生效规则版本，切换需显式生效时刻。
- 封存项目禁止写入/修改（ErrSealed）。
- 冻结快照不可被后到结果静默改写。

## 运行
```
go run ./cmd/qcrule --addr :8080 --db qcrule.db
go run ./cmd/qcrule --smoke-test
```

## 持久化
SQLite（WAL），表：test_projects / control_batches / qc_results / instrument_events /
rule_versions / drift_metrics / review_decisions / audit_snapshots。重启后从最后持久化
状态恢复，未处理时间窗可重放。
