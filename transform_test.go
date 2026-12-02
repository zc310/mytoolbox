package main

import (
	"strings"
	"testing"
)

func TestEncodingRoundTrip(t *testing.T) {
	for _, charset := range []string{"UTF-8", "UTF-16", "UTF-32", "GBK", "GB2312", "GB18030"} {
		for _, operation := range []string{"Base64", "URL", "Hex", "HTML", "Base64 + Zlib", "Base64 + 双重 Zlib"} {
			t.Run(charset+"/"+operation, func(t *testing.T) {
				const input = "你好 <Go> & test"
				encoded, err := transform("编码 / 解码", operation, charset, input, false)
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := transform("编码 / 解码", operation, charset, encoded, true)
				if err != nil || decoded != input {
					t.Fatalf("got %q, %v", decoded, err)
				}
			})
		}
	}
}

func TestHashAndErrors(t *testing.T) {
	got, err := transform("哈希", "MD5", "UTF-8", "abc", false)
	if err != nil || got != "900150983cd24fb0d6963f7d28e17f72" {
		t.Fatalf("MD5 = %q, %v", got, err)
	}
	if _, err := transform("编码 / 解码", "Base64", "UTF-8", "invalid!", true); err == nil {
		t.Fatal("invalid Base64 accepted")
	}
	if _, err := transform("编码 / 解码", "Hex", "GBK", "😀", false); err == nil {
		t.Fatal("unrepresentable character accepted")
	}
}

func TestMinifyAndTimestamps(t *testing.T) {
	got, err := transform("代码压缩", "CSS", "UTF-8", "body { color: red; }", false)
	if err != nil || strings.Contains(got, " ") {
		t.Fatalf("CSS = %q, %v", got, err)
	}
	got, err = timestamps("1352397861\n1352397861001\n1351700038292387000")
	if err != nil || len(strings.Split(got, "\n")) != 3 {
		t.Fatalf("timestamps = %q, %v", got, err)
	}
	if _, err := timestamps("not-a-timestamp"); err == nil {
		t.Fatal("invalid timestamp accepted")
	}
}
