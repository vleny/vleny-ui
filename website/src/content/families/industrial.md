---
preview: "../../assets/previews/industrial.png"
previewAlt: "工业控制预览：压力表、温度计、液位罐、七段数码管、指示灯、旋钮与报警横幅。"
previewCaption: "工业控制页。同一份 <code>bind.Tag</code> 同时喂给指针、刻度、数码管和指示灯。"
leadHtml: "过程读数、可写设定值与报警。控件只认缓存快照，不碰设备；协议客户端留在库外，把读数推进 <code>bind.Tag</code> 即可。"
noteHtml: "控件只画调用方给的值与文案；读、写、质量和报警状态都不属于本库。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 保存最新读数、质量与时间 | `bind.Tag`，只读控件接收 `Source` |
| 指针式压力 / 转速表 | `industrial.Gauge` |
| 可写的温度 / 流量设定值 | `industrial.Knob`，接收 `Binding` |
| 泵、阀、工位的状态灯 | `industrial.LED` |
| 罐体或料仓液位 | `industrial.Tank` |
| 温度计式读数 | `industrial.Thermometer` |
| 固定位数的数字面板 | `industrial.SevenSegment` |
| 活动报警列表与确认 | `industrial.AlarmBanner` |
