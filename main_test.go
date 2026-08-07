package main

import "testing"

func TestSlugifyBasic(t *testing.T) {
	got := slugify("Hello, World!")
	if got != "hello-world" {
		t.Errorf("期望 hello-world, 得到 %q", got)
	}
}

func TestSlugifyCollapse(t *testing.T) {
	got := slugify("a   b --- c")
	if got != "a-b-c" {
		t.Errorf("期望 a-b-c, 得到 %q", got)
	}
}

func TestSlugifyTrim(t *testing.T) {
	got := slugify("!!标题!!")
	if got != "标题" {
		t.Errorf("期望 标题, 得到 %q", got)
	}
}
