# go-slugify

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

把标题转成 URL 友好的 slug，零依赖。

## 用法

```bash
go run . "Hello, World!"   # hello-world
go run . "My First Post"   # my-first-post
```

小写、非字母数字统一换成连字符、压缩连续连字符、去掉首尾连字符。中文目前是直接保留（不转拼音），需要拼音 slug 的话可以再接 go-pinyin。
