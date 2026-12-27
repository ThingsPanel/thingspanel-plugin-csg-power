# ThingsPanel 南方电网连接器

[在 ThingsPanel 资源中心查看南方电网用电账户的接入说明](https://r.thingspanel.cn/marketplace/plugins/device/csg-power)

本连接器使用南网在线（95598.csg.cn）已授权会话，发现该会话绑定的用电户号，并读取余额、欠费和昨日用电量。它不发送验证码、不执行登录、不缴费，也不提供写入操作。

## 配置

在服务接入点填写固定且唯一的 `source_id`、南网在线会话令牌 `auth_token` 和客户编号 `cust_number`。令牌和客户编号按敏感字段处理，平台表单将令牌标记为密码输入。会话必须由账户所有者通过官方渠道取得并仍有效。

设备发现会将上游绑定 ID 作为 `remote_id`。目前采集的遥测键和单位如下。

| 键 | 单位 | 来源 |
| --- | --- | --- |
| `balance_yuan` | 元 | `charge/queryUserAccountNumberSurplus` 的 `balance` |
| `arrears_yuan` | 元 | 同一接口的 `arrears` |
| `yesterday_kwh` | kWh | `charge/queryDayElectricByMPointYesterday` 的 `power` |

只发布上游实际返回且可解析为有限数值的字段。可选读数暂缺时会跳过该字段。若没有任何可用数值，采集失败，不生成占位遥测。

## 测试模拟器

模拟器仅依赖 Python 3 标准库，监听 `0.0.0.0:18095`，模拟主机名为 `sim-csg-power`。模拟会话为 `sim-authorized-session`，户号 ID 为 `sim-account-001`。

```sh
python3 live/sim.py
GOMAXPROCS=2 go test ./...
GOMAXPROCS=2 go test -tags=tpsim ./...
```

`live/case.json` 是模拟器验收配置。带 `tpsim` 标签的构建才接受 `test_base_url`，且只允许 HTTP 主机名 `sim-csg-power`。普通构建拒绝该覆盖字段，并始终使用固定的南网 HTTPS 地址。模拟器数据不可当作真实设备验收结果。

## 能力边界

- 只支持南网在线会话已绑定的用电户号。发现与采集均使用官方只读接口。
- 不含短信登录、会话续期、账户绑定、缴费、控制命令或其他省网协议。
- 真实南网 API 可用性、账号权限和返回字段因地区及站点版本而异。本仓库无真实设备和真实账户，未进行生产联网验证。
- 会话过期或官方状态异常会让采集失败，不会绕过认证或访问控制。

## 许可和来源

本项目按 GPL-3.0-only 分发，完整文本见 [`LICENSE`](LICENSE)。南网接口字段映射和只读请求路径参考 MiHomeHub 上游 `Services/Utilities/CsgUtilityProvider.cs`，其版权和许可证归属、源文件提交及本连接器改写范围见 [`NOTICE`](NOTICE)。
