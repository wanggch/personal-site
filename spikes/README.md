# spikes

技术预研的一次性原型，结论见 [`docs/personal-site/技术预研.md`](../docs/personal-site/技术预研.md)。这里的代码只用来回答预研问题，不要搬进正式代码；正式实现按任务清单重新写。

| 目录 | 验证内容 | 运行方式 |
| --- | --- | --- |
| `sqlitecheck/` | S-01 中文全文搜索、S-03 批量 upsert 耗时、S-04 在线备份、S-05 内存占用 | `go run ./sqlitecheck -dir <临时目录>` |
| `realip/` | S-02 只信任本机 nginx 传来的访客 IP | `go test -count=3 ./realip` |

在服务器上运行（S-05）：

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tmp/sqlitecheck ./sqlitecheck
D=$(ssh racknerd 'mktemp -d /tmp/personal-site-spike.XXXXXX')
scp /tmp/sqlitecheck "racknerd:$D/"
ssh racknerd "cd $D && trap 'rm -rf $D' EXIT; nice -n 10 timeout 300 ./sqlitecheck -dir $D/data"
```
