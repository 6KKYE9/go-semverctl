# go-semverctl

管版本号的小工具，按 SemVer 2.0.0 规范来：升 major/minor/patch、比较两个版本、校验格式。纯标准库，脚本里调用很方便。

```bash
go-semverctl bump patch 1.2.3      # 输出 1.2.4
go-semverctl bump minor 1.2.3      # 输出 1.3.0
go-semverctl cmp 1.2.3 1.2.4       # 输出 -1
go-semverctl valid 1.2.3-rc.1      # 输出 ok
```

几个规范上的细节都处理了：

- bump 之后清掉预发标签和构建元数据（正式发布不该带 `rc.1`）
- 预发版本低于正式版本：`1.0.0-rc.1` < `1.0.0`
- 预发标签按点分块逐个比，数字块低于字母块：`rc.2` > `rc.1`

## License

MIT
