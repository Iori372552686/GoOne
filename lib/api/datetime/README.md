# lib/api/datetime

[功能] 提供缓存时钟、Unix 时间戳、时区换算和日历判断。服务可用 `DefaultDateTimeTick` 注册周期刷新任务，独立调用可显式执行 `Tick`。

## 安装

[版本] 需要 Go 1.25.4 或更新版本。以下命令在模块的首发标签发布后可执行。

```sh
go get github.com/Iori372552686/GoOne/lib/api/datetime@v0.1.2
```

## 示例

[用法] 将示例保存为消费者模块中的 `main.go`，执行 `go run .`。

```go
package main

import (
	"fmt"
	"github.com/Iori372552686/GoOne/lib/api/datetime"
)

func main() {
	datetime.Tick()
	fmt.Println(datetime.NowInt64(), datetime.NowMs())
}
```


## 日历比较与固定偏移

- `IsSame*`（按日历比较的版本）和 `HowDiff*` 按 UTC 读取日历字段，周采用 ISO 周，不受进程本地时区影响。按秒取整的 `IsSame*BySec` 不变。
- `Same*` / `Diff*` 仍以系统时钟为参考；对应的 `*At` 版本可在最后一个参数传入参考 Unix 秒（`0` 表示 Unix 纪元）。这些函数只平移参考时间，`t1` 和窗口边界应已使用同一种时间表示。
- `LocalTimestamp` 返回加了偏移的秒数，用于当地钟表时间计算，不代表新的绝对时刻。`local_tz=true` 时不平移；否则 `utc_offset` 为非零时使用指定的分钟值，为零时按国家码查表（忽略大小写，未知回退为零）。此函数仍把输入秒数 `0` 视为系统当前时间。
- `AppInTimeRangeByZone` 比较的是平移后的时间，区间含起点、不含终点。如果配置用玩家当地钟表时间，先把配置按 UTC 编码，比较时只平移玩家时间一次；如果配置存的是绝对时刻，直接比较 Unix 秒。
- 国家表只提供固定偏移，不随日期处理夏令时，也不能精确覆盖多时区国家。例如 ES 使用西班牙大陆标准时（UTC+01:00），US 保留 UTC−08:00。
