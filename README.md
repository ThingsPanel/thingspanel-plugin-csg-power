# ThingsPanel 南方电网连接器

使用南网在线（95598.csg.cn）的授权会话，查看已绑定户号的余额、欠费和昨日用电量。

[在 ThingsPanel 资源中心查看插件](https://r.thingspanel.cn/marketplace/plugins/device/csg-power)

## 在 ThingsPanel 中接入

1. 管理员在平台可安装列表中查找 `csg-power`，安装并确认服务运行。
2. 租户打开「设备接入 → 三方接入」，选择插件并新建接入点。按本文填写参数，将敏感凭据保存在受控配置中。
3. 保存并发现设备，选择目标户号并绑定。打开设备详情，核对读数和单位，再等一次上报，检查更新时间。

## 配置

在服务接入点填写固定且唯一的 `source_id`、南网在线会话令牌 `auth_token` 和客户编号 `cust_number`。令牌和客户编号按敏感字段处理，平台表单将令牌标记为密码输入。会话必须由账户所有者通过官方渠道取得并仍有效。

设备发现会将南网绑定 ID 作为 `remote_id`。目前采集的遥测键和单位如下。

| 键 | 单位 | 来源 |
| --- | --- | --- |
| `balance_yuan` | 元 | `charge/queryUserAccountNumberSurplus` 的 `balance` |
| `arrears_yuan` | 元 | 同一接口的 `arrears` |
| `yesterday_kwh` | kWh | `charge/queryDayElectricByMPointYesterday` 的 `power` |

只发布南网实际返回且可解析为有限数值的字段。可选读数暂缺时会跳过该字段。若没有任何可用数值，采集失败，不生成占位遥测。

## 使用限制

- 只支持南网在线会话已绑定的用电户号。发现与采集均使用官方只读接口。
- 不含短信登录、会话续期、账户绑定、缴费、控制命令或其他省网协议。

接口可用性和返回字段因地区、账号权限及站点版本而异。会话过期后请通过官方渠道重新授权并更新接入点。

[许可证](LICENSE) · [版权与修改声明](NOTICE)
