// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package validators

import "strings"

// CNMobile 验证中国大陆的手机号码
//
// 支持可选的 0、86、086、+86 前缀；号码部分为 1 开头的 11 位数字。
func CNMobile(val string) bool {
	// 可选的前缀 0、86、086、+86
	// 号码为 1 开头的 11 位数字

	if len(val) == 0 {
		return false
	}

	if val[0] == '0' || val[0] == '+' {
		val = val[1:]
	}

	val = strings.TrimPrefix(val, "86")

	if len(val) != 11 {
		return false
	}

	if val[0] != '1' {
		return false
	}

	return Digit(val[1:])
}

// 匹配大陆电话
const cnPhonePattern = `((\d{3,4})-?)?` + // 区号
	`\d{5,10}` + // 号码，95500 等 5 位数的，7 位，8 位，以及 400 开头的 10 位数
	`(-\d{1,4})?` // 分机号，分机号的连接符号不能省略。

// CNPhone 验证中国大陆的电话号码
//
// 支持如下格式：
//
//	0578-12345678-1234
//	057812345678-1234
//
// 若存在分机号，则分机号的连接符不能省略。
func CNPhone(val string) bool { return Regexp("^" + cnPhonePattern + "$")(val) }

// CNTel 验证手机和电话类型
func CNTel(val string) bool { return CNMobile(val) || CNPhone(val) }
