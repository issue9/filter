// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package filter

import (
	"maps"
	"slices"

	"github.com/issue9/localeutil"
)

// Collector 过滤器的错误信息收集函数
type Collector func(name string, reason localeutil.Stringer)

// Map [Collector] 收集的错误信息的存取接口
//
// 该对象可由 [CreateMapCollector] 创建。
// 该对象同时实现了 [error] 和 [localeutil.Appender] 接口。
type Map map[string][]localeutil.Stringer

func (f Map) collect(name string, reason localeutil.Stringer) {
	if s, found := f[name]; found {
		f[name] = append(s, reason)
	} else {
		f[name] = []localeutil.Stringer{reason}
	}
}

// Collectors 将多个 [Collector] 合并为一个 [Collector]
func Collectors(c ...Collector) Collector {
	return func(name string, reason localeutil.Stringer) {
		for _, cc := range c {
			cc(name, reason)
		}
	}
}

// CreateMapCollector 创建一个以 map 形式保存的 [Collector] 实现
//
// 返回的 Map 用于存取已经收集的错误信息，Collector 则可以传递给 [New] 的 collector 参数。
func CreateMapCollector() (Map, Collector) {
	f := Map{}
	return f, f.collect
}

func (m Map) Error() string { return m.LocaleString(nil) }

// LocaleString 将当前对象转换为本地化字符串
func (m Map) LocaleString(p *localeutil.Printer) string { return string(m.Append(nil, p)) }

// Append 将当前对象的本地化放入 bs 之中并返回
func (m Map) Append(bs []byte, p *localeutil.Printer) []byte {
	if len(m) == 0 {
		return bs
	}

	keys := slices.Collect(maps.Keys(m))
	slices.Sort(keys)

	for _, k := range keys {
		bs = append(bs, k...)
		bs = append(bs, ':')
		for _, vv := range m[k] {
			if ap, ok := vv.(localeutil.Appender); ok {
				bs = ap.Append(bs, p)
			} else {
				bs = append(bs, vv.LocaleString(p)...)
			}
			bs = append(bs, ';')
		}
		bs = append(bs, '\n')
	}

	return bs
}
