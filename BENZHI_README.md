基于 Go 实现的协作机器人安全联控系统项目，一款工业机器人安全控制服务，完成机械臂模式切换、安全区速度/分离监测、力矩碰撞检测、末端工具快换、围栏联锁与急停恢复管理。

# CollaborativeRobotSafetyControl

CollaborativeRobotSafetyControl 是工业协作机器人的安全控制服务。机械臂按任务在手动、自动、协作模式之间切换，安全区监测人员在场的速度与分离，力矩遥测驱动碰撞判定与降速，末端工具按任务快换并锁紧确认，围栏门与急停链保证人员安全，运行过程逐条写入轨迹记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/cobotsafe -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `POST /api/v1/mode` 切换机械臂模式
- `POST /api/v1/servos/enable` 批量使能伺服
- `GET /api/v1/robot` 查询机械臂与关节状态
- `GET /api/v1/zones` 查询安全区状态
- `POST /api/v1/zones/enter` 人员进入安全区
- `POST /api/v1/tool/change` 末端工具快换
- `POST /api/v1/estop` 触发急停
- `POST /api/v1/estop/reset` 急停复位
- `GET /healthz` 健康检查

## 状态机

- 机械臂模式：manual -> automatic -> collaborative -> stopped -> recovered
- 安全区：monitored -> active -> breached -> recovered
- 工具：absent -> engaged -> locked -> released
