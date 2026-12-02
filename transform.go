package main

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"hash/adler32"
	"hash/crc32"
	"html"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/htruong/go-md2"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	minhtml "github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"golang.org/x/crypto/md4"
	"golang.org/x/crypto/ripemd160"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/encoding/unicode/utf32"
)

func characterEncoding(name string) (encoding.Encoding, error) {
	switch name {
	case "UTF-8":
		return encoding.Nop, nil
	case "UTF-16":
		return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), nil
	case "UTF-32":
		return utf32.UTF32(utf32.LittleEndian, utf32.UseBOM), nil
	case "GBK", "GB2312":
		return simplifiedchinese.GBK, nil
	case "GB18030":
		return simplifiedchinese.GB18030, nil
	default:
		return nil, fmt.Errorf("未知字符集：%s", name)
	}
}

func transform(category, operation, charset, input string, decode bool) (string, error) {
	if category == "时间戳" {
		return timestamps(input)
	}
	// HTML entities operate on text, not on the bytes of a legacy character set.
	if category == "编码 / 解码" && operation == "HTML" {
		if decode {
			return html.UnescapeString(input), nil
		}
		return html.EscapeString(input), nil
	}
	if category == "代码压缩" {
		m := minify.New()
		m.AddFunc("text/html", minhtml.Minify)
		m.AddFunc("text/css", css.Minify)
		m.AddFunc("text/javascript", js.Minify)
		media := map[string]string{"HTML": "text/html", "CSS": "text/css", "JavaScript": "text/javascript"}[operation]
		if media == "" {
			return "", fmt.Errorf("未知压缩类型：%s", operation)
		}
		return m.String(media, input)
	}
	enc, err := characterEncoding(charset)
	if err != nil {
		return "", err
	}
	if decode {
		if category != "编码 / 解码" {
			return "", fmt.Errorf("此工具不支持解码")
		}
		raw, err := decodeBytes(operation, input)
		if err != nil {
			return "", err
		}
		result, err := enc.NewDecoder().Bytes(raw)
		if err != nil {
			return "", err
		}
		if !utf8.Valid(result) {
			return "", fmt.Errorf("解码结果不是有效的 %s 文本", charset)
		}
		return string(result), nil
	}
	raw, err := enc.NewEncoder().Bytes([]byte(input))
	if err != nil {
		return "", err
	}
	switch category {
	case "编码 / 解码":
		return encodeBytes(operation, raw)
	case "哈希":
		return hashBytes(operation, raw)
	default:
		return "", fmt.Errorf("未知工具分类：%s", category)
	}
}

func encodeBytes(operation string, raw []byte) (string, error) {
	switch operation {
	case "Base64":
		return base64.StdEncoding.EncodeToString(raw), nil
	case "URL":
		return url.QueryEscape(string(raw)), nil
	case "Hex":
		return hex.EncodeToString(raw), nil
	case "HTML":
		return html.EscapeString(string(raw)), nil
	case "Base64 + Zlib", "Base64 + 双重 Zlib":
		count := 1
		if operation == "Base64 + 双重 Zlib" {
			count = 2
		}
		for i := 0; i < count; i++ {
			var b bytes.Buffer
			w := zlib.NewWriter(&b)
			if _, err := w.Write(raw); err != nil {
				return "", err
			}
			if err := w.Close(); err != nil {
				return "", err
			}
			raw = b.Bytes()
		}
		return base64.StdEncoding.EncodeToString(raw), nil
	default:
		return "", fmt.Errorf("未知编码：%s", operation)
	}
}

func decodeBytes(operation, input string) ([]byte, error) {
	switch operation {
	case "Base64":
		return base64.StdEncoding.DecodeString(input)
	case "URL":
		s, err := url.QueryUnescape(input)
		return []byte(s), err
	case "Hex":
		return hex.DecodeString(input)
	case "HTML":
		return []byte(html.UnescapeString(input)), nil
	case "Base64 + Zlib", "Base64 + 双重 Zlib":
		raw, err := base64.StdEncoding.DecodeString(input)
		if err != nil {
			return nil, err
		}
		count := 1
		if operation == "Base64 + 双重 Zlib" {
			count = 2
		}
		for i := 0; i < count; i++ {
			r, err := zlib.NewReader(bytes.NewReader(raw))
			if err != nil {
				return nil, err
			}
			raw, err = io.ReadAll(io.LimitReader(r, 32<<20+1))
			closeErr := r.Close()
			if err != nil {
				return nil, err
			}
			if closeErr != nil {
				return nil, closeErr
			}
			if len(raw) > 32<<20 {
				return nil, fmt.Errorf("解压结果超过 32 MiB")
			}
		}
		return raw, nil
	default:
		return nil, fmt.Errorf("未知编码：%s", operation)
	}
}

func hashBytes(operation string, raw []byte) (string, error) {
	var h hash.Hash
	switch operation {
	case "Adler32":
		h = adler32.New()
	case "CRC32":
		h = crc32.NewIEEE()
	case "MD2":
		h = md2.New()
	case "MD4":
		h = md4.New()
	case "MD5":
		h = md5.New()
	case "SHA1":
		h = sha1.New()
	case "SHA224":
		h = sha256.New224()
	case "SHA256":
		h = sha256.New()
	case "SHA512":
		h = sha512.New()
	case "RIPEMD160":
		h = ripemd160.New()
	default:
		return "", fmt.Errorf("未知哈希：%s", operation)
	}
	_, _ = h.Write(raw)
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func timestamps(input string) (string, error) {
	var lines []string
	for _, line := range strings.Split(input, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return "", fmt.Errorf("无效时间戳 %q：%w", s, err)
		}
		digits := len(strings.TrimLeft(s, "+-"))
		var t time.Time
		switch {
		case digits <= 10:
			t = time.Unix(n, 0)
		case digits <= 13:
			t = time.UnixMilli(n)
		case digits <= 16:
			t = time.UnixMicro(n)
		default:
			t = time.Unix(0, n)
		}
		lines = append(lines, t.Local().Format("2006-01-02 15:04:05.999999999 MST"))
	}
	return strings.Join(lines, "\n"), nil
}
