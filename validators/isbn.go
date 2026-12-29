// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package validators

import "bytes"

// ISBN 判断是否为合法的 [ISBN] 串号
//
// 可以同时判断 [ISBN10] 和 [ISBN13]
//
// [ISBN]: https://zh.wikipedia.org/wiki/%E5%9B%BD%E9%99%85%E6%A0%87%E5%87%86%E4%B9%A6%E5%8F%B7
func ISBN(val []byte) bool {
	if bytes.IndexByte(val, '-') > -1 {
		val = eraseMinus(val)
	}

	switch len(val) {
	case 10:
		return isISBN10(val)
	case 13:
		return isISBN13(val)
	default:
		return false
	}
}

// ISBN10 判断是否为合法的 ISBN10
func ISBN10(val []byte) bool {
	if bytes.IndexByte(val, '-') > -1 {
		val = eraseMinus(val)
	}
	return isISBN10(val)
}

// ISBN13 判断是否为合法的 ISBN13
func ISBN13(val []byte) bool {
	if bytes.IndexByte(val, '-') > -1 {
		val = eraseMinus(val)
	}
	return isISBN13(val)
}

// isbn10 的校验位对应的值
var isbn10Map = []byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'x', '0'}

func isISBN10(val []byte) bool {
	if len(val) != 10 {
		return false
	}

	sum := 0
	for i := range 9 {
		v := val[i]
		if v < '0' || v > '9' {
			return false
		}

		sum += int(v-'0') * (10 - i)
	}

	last := val[9]
	if last == 'X' {
		last = 'x'
	}
	return isbn10Map[11-sum%11] == last
}

func isISBN13(val []byte) bool {
	if len(val) != 13 {
		return false
	}

	sum := 0
	for i := range 12 {
		v := val[i]
		if v < '0' || v > '9' {
			return false
		}
		if i%2 == 0 {
			sum += int(v - '0')
		} else {
			sum += int(v-'0') * 3
		}
	}

	last := val[12]
	if last < '0' || last > '9' {
		return false
	}
	return ((10 - sum%10) % 10) == int(last-'0')
}

// eraseMinus 过滤减号(-)符号，不修改 val 本身
func eraseMinus(val []byte) []byte {
	return bytes.ReplaceAll(val, []byte("-"), nil)
}
