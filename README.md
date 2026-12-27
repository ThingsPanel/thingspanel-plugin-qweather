# ThingsPanel 和风天气连接器

[在 ThingsPanel 资源中心查看和风天气当前实况的接入说明](https://r.thingspanel.cn/marketplace/plugins/device/qweather)

这个插件把一个经纬度地点作为 ThingsPanel 只读设备，采集和风天气 v1 当前实况。它需要用户在和风天气控制台获得的 API Key 和可访问的 API Host。连接器不提供密钥，也不会绕过认证。

## 配置

在服务配置中填写 API Key、纬度和经度。API Host 可留空，默认使用 `api.qweather.com`。有专属 Host 时只填写主机名。地点名称可选。保存后发现一个 remote_id 为两位小数经纬度的设备。

API Key 通过 `X-QW-Api-Key` 请求头发送，表单标记为密码字段。采集超时为 10 秒，响应体最多读取 1 MiB。生产构建只使用 HTTPS，并拒绝带端口、路径或 scheme 的 API Host。错误状态、错误 API code、缺失或越界温度都会导致本轮采集失败，不会生成替代读数。

当前上报字段为 `temperature_c`，以及 API 返回时的 `feels_like_c`、`humidity_percent`、`cloud_cover_percent`、`pressure_hpa`、`wind_speed_mps`、`wind_direction_deg` 和 `valid_time`。温湿度和云量转换为百分比，风速保持米/秒，温度为摄氏度，气压为百帕，风向为角度。插件只实现当前实况，不提供逐日、逐时预报，也不包含城市搜索。

## 本地模拟验收

`live/sim.py` 使用 Python 3 标准库，在 `0.0.0.0:8081` 监听，并模拟主机名 `sim-qweather`。在运行验收二进制的环境中，让 `sim-qweather` 解析到模拟器地址，例如同一容器网络的服务名或本机 hosts 映射。模拟器只接受 `simulator-key`。

```sh
python3 live/sim.py
# 另一个终端中，使用独立测试构建。此构建标签才允许 HTTP 和端口。
GOMAXPROCS=2 go build -tags tpsim -o /tmp/qweather-tpsim .
```

`live/case.json` 给出配置、预期 remote_id、非空数值断言和验收边界。普通生产构建不会允许模拟器的 HTTP endpoint。

## 验证

```sh
GOMAXPROCS=2 go test ./...
GOMAXPROCS=2 go test -tags tpsim ./...
```

## 许可与来源

GPL-3.0-only，见 [LICENSE](LICENSE) 和 [NOTICE](NOTICE)。协议兼容参考及修改范围已在 NOTICE 说明。
