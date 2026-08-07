package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

// 把任意标题转成 URL 友好的 slug。
// 规则：小写、非字母数字换成连字符、折叠连续连字符、去首尾连字符。
// 中文这里不转拼音，直接丢掉（要保留中文 slug 的另说）。
func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case unicode.IsSpace(r) || unicode.IsPunct(r):
			// 英文标点也当分隔符，统一成连字符
			b.WriteRune('-')
		}
	}
	out := b.String()
	// 把多个连字符压成一个，免得 "a - b" 变 "a---b"
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	out = strings.Trim(out, "-")
	return out
}

func main() {
	args := os.Args[1:]
	var texts []string
	for _, a := range args {
		if a == "-h" || a == "--help" {
			fmt.Println("go-slugify 转 URL slug")
			fmt.Println("用法: go-slugify <标题> ...")
			return
		}
		texts = append(texts, a)
	}
	if len(texts) == 0 {
		fmt.Println("给个标题呗")
		return
	}
	for _, t := range texts {
		fmt.Println(slugify(t))
	}
}
