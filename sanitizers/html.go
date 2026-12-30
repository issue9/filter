// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package sanitizers

import (
	"strings"

	"golang.org/x/net/html"
)

var nl2brReplacer = strings.NewReplacer(
	"\r\n", "<br />",
	"\n", "<br />",
	"\r", "<br />",
)

// NL2BR 将换行符转换为 <br />
func NL2BR(v *string) { *v = nl2brReplacer.Replace(*v) }

// BR2NL 将 <br /> 转换为换行符
func BR2NL(v *string) {
	var b strings.Builder
	z := html.NewTokenizer(strings.NewReader(*v))

	for {
		tt := z.Next()
		raw := z.Raw()

		if tt == html.StartTagToken || tt == html.SelfClosingTagToken {
			name, _ := z.TagName()
			if strings.EqualFold(string(name), "br") {
				b.WriteByte('\n')
				continue
			}
		}

		b.Write(raw)
		if tt == html.ErrorToken {
			break
		}
	}

	*v = b.String()
}

// NL2P 将换行符转换为 <p> 包含的元素
//
// 规则如下：
//
//	l1  => <p>l1</p>
//	l1\nl2 => <p>l1</p><p>l2</p>
func NL2P(v *string) {
	if *v == "" {
		return
	}

	// 与 bufio.ScanLines 一致：忽略末尾的换行符，并去掉每行末尾的 \r。
	s := strings.TrimSuffix(*v, "\n")
	var b strings.Builder
	for line := range strings.SplitSeq(s, "\n") {
		b.WriteString("<p>")
		b.WriteString(strings.TrimSuffix(line, "\r"))
		b.WriteString("</p>")
	}

	*v = b.String()
}

// P2NL 将 <p> 标签移除，并在 </p> 处替换为换行符
//
// 支持大小写混合以及带属性的 <p> 标签。
func P2NL(v *string) {
	var b strings.Builder
	z := html.NewTokenizer(strings.NewReader(*v))

	for {
		tt := z.Next()
		// TagName 会规范化标签名，先保留原始字节。
		raw := string(z.Raw())

		if tt == html.StartTagToken || tt == html.SelfClosingTagToken || tt == html.EndTagToken {
			name, _ := z.TagName()
			if strings.EqualFold(string(name), "p") {
				if tt == html.EndTagToken {
					b.WriteByte('\n')
				}
				continue
			}
		}

		b.WriteString(raw)
		if tt == html.ErrorToken {
			break
		}
	}

	*v = b.String()
}

// EscapeScript 将 script 元素转义为可显示文本，其它 HTML 保持不变。
//
// 这不是通用的 HTML 清理函数，不能用于清理不可信 HTML。
func EscapeScript(v *string) {
	var b strings.Builder
	z := html.NewTokenizer(strings.NewReader(*v))
	inScript := false

	for {
		tt := z.Next()
		raw := z.Raw()

		if inScript {
			if tt == html.EndTagToken {
				name, _ := z.TagName()
				if strings.EqualFold(string(name), "script") {
					b.WriteString(html.EscapeString(string(raw)))
					b.WriteString("</pre>")
					inScript = false
					continue
				}
			}

			if tt == html.ErrorToken {
				b.WriteString(html.EscapeString(string(raw)))
				b.WriteString("</pre>")
				break
			}

			b.WriteString(html.EscapeString(string(raw)))
			continue
		}

		if tt == html.StartTagToken || tt == html.SelfClosingTagToken {
			name, _ := z.TagName()
			if strings.EqualFold(string(name), "script") {
				b.WriteString("<pre>")
				b.WriteString(html.EscapeString(string(raw)))
				inScript = true
				continue
			}
		}

		b.Write(raw)
		if tt == html.ErrorToken {
			break
		}
	}

	*v = b.String()
}
