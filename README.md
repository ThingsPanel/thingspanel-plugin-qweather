# ThingsPanel 和风天气连接器

查看指定地点的和风天气实况。每个接入点对应一个地点，需自备和风天气控制台签发的 API Key，并确保插件可以访问服务地址。

[在 ThingsPanel 资源中心查看插件](https://r.thingspanel.cn/marketplace/plugins/device/qweather)

## 在 ThingsPanel 中接入

1. 管理员在平台可安装列表中查找 `qweather`，安装并确认服务运行。
2. 租户打开「设备接入 → 三方接入」，选择插件并新建接入点。按本文填写参数，将敏感凭据保存在受控配置中。
3. 保存并发现设备，选择目标地点并绑定。打开设备详情，核对读数和单位，再等一次上报，检查更新时间。

## 配置

在服务配置中填写 `api_key`、纬度 `latitude` 和经度 `longitude`。API Host（`api_host`）可留空，默认使用 `api.qweather.com`。有专属 Host 时只填写主机名。地点名称可选。保存后发现一个 remote_id 为两位小数经纬度的设备。

API Key 通过 `X-QW-Api-Key` 请求头发送，表单标记为密码字段。采集超时为 10 秒，响应体最多读取 1 MiB。插件只使用 HTTPS，并拒绝带端口、路径或 scheme 的 API Host。错误状态、错误 API code、缺失或越界温度都会导致本轮采集失败，不会生成替代读数。

当前上报字段为 `temperature_c`，以及 API 返回时的 `feels_like_c`、`humidity_percent`、`cloud_cover_percent`、`pressure_hpa`、`wind_speed_mps`、`wind_direction_deg` 和 `valid_time`。湿度和云量转换为百分比，风速保持米/秒，温度为摄氏度，气压为百帕，风向为角度。插件只实现当前实况，不提供逐日、逐时预报，也不包含城市搜索。

[许可证](LICENSE) · [版权与修改声明](NOTICE)
