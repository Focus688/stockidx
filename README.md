# StockIDX

A股指数实时查询 CLI — Go 语言实现。

## 安装

```bash
go install github.com/Focus688/stockidx@latest
```

或者下载 [Release](https://github.com/Focus688/stockidx/releases) 页面编译好的二进制。

## 使用

```bash
stockidx              # 查全部 5 个指数
stockidx sh           # 只查上证指数
stockidx sz cy        # 深证成指 + 创业板指
```

终端输出带颜色，管道输出自动 JSON（机器可读）。

## API

数据来源：新浪财经 `hq.sinajs.cn`（国内直连，免翻墙）。

## 开发

```bash
make test        # 跑测试
make lint        # go vet + gofmt
make build       # 编译
make cross       # 交叉编译 (linux/darwin/arm64)
```

## 许可

MIT
