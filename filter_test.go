// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package filter

import (
	"errors"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/localeutil"

	"github.com/issue9/filter/validators"
)

type object struct {
	Name string `json:"name"`
	Age  int
}

func newFilter(exitOnError bool, name string) (*Filter, Map) {
	m, c := CreateMapCollector()
	return New(name, exitOnError, c), m
}

func TestFilter_ApplyFilter(t *testing.T) {
	a := assert.New(t, false)

	f, c := newFilter(false, "")
	f1 := f.ApplyFilter("v1", func(f *Filter) {
		f.AddReason("f1", localeutil.StringPhrase("s1"))
		f2 := f.ApplyFilter("", func(f *Filter) {
			f.AddError("f2", errors.New("s2"))
			f.ApplyFilter("f3", func(f *Filter) {
				f.AddError("f4", errors.New("s4"))
			})
		})
		a.Equal(f2, f)
	})
	a.Equal(f1, f)

	a.Equal(c, map[string][]localeutil.Stringer{
		"v1.f1":    {localeutil.StringPhrase("s1")},
		"v1.f2":    {localeutil.StringPhrase("s2")},
		"v1.f3.f4": {localeutil.StringPhrase("s4")},
	}).True(f.HasError())

	f, c = newFilter(true, "parent")
	f.ApplyFilter("v1", func(sf *Filter) {
		a.False(sf.HasError()).False(f.HasError())
		sf.AddReason("f1", localeutil.Phrase("s1"))
		a.True(sf.HasError()).True(f.HasError())
		sf.AddReason("f2", localeutil.Phrase("s2")) // exitOnError 后不再收集
	})
	a.True(f.HasError())
	a.Equal(c, map[string][]localeutil.Stringer{
		"parent.v1.f1": {localeutil.Phrase("s1")},
	})

	// 嵌套子过滤器的错误也立即冒泡到最外层
	f, c = newFilter(false, "parent")
	f.ApplyFilter("v1", func(sf *Filter) {
		sf.ApplyFilter("v2", func(ssf *Filter) {
			ssf.AddReason("f1", localeutil.Phrase("s1"))
			a.True(ssf.HasError()).True(sf.HasError()).True(f.HasError())
		})
	})
	a.True(f.HasError())
	a.Equal(c, map[string][]localeutil.Stringer{
		"parent.v1.v2.f1": {localeutil.Phrase("s1")},
	})
}

func TestFilter_Free(t *testing.T) {
	a := assert.New(t, false)
	_, c := CreateMapCollector()

	f := New("dirty", true, c)
	f.AddReason("k", localeutil.Phrase("v"))
	a.Equal(f.Name(), "dirty").True(f.HasError()).True(f.ExitOnError())
	f.Free()
	a.Empty(f.Name()).False(f.HasError()).False(f.ExitOnError()).True(f.isFree)
	a.Panic(func() { f.AddReason("k", localeutil.Phrase("v")) })

	// 重复释放不应将同一指针多次放回池中
	f.Free()
	f1 := New("f1", true, c)
	f2 := New("f2", true, c)
	a.True(f1 != f2)
	f1.Free()
	f2.Free()

	// 回调内提前释放，ApplyFilter 收尾的 Free 应幂等，且对象仍被归还池
	parent := New("p", true, c)
	var child *Filter
	parent.ApplyFilter("v1", func(sf *Filter) {
		child = sf
		sf.Free()
	})
	next := New("n", true, c)
	a.True(child == next)
	next.Free()
	parent.Free()
}

func TestFilter_Reset(t *testing.T) {
	a := assert.New(t, false)
	m, c := CreateMapCollector()

	parent := New("parent", false, c)
	child := New("child", false, c)
	child.parent = parent
	child.Reset("new", false, c)
	a.Nil(child.parent)
	child.AddReason("k", localeutil.Phrase("v"))
	a.False(parent.HasError()).True(child.HasError())
	a.Equal(m, map[string][]localeutil.Stringer{
		"new.k": {localeutil.Phrase("v")},
	})
	child.Free()
	parent.Free()
}

func TestFilter_AddReason(t *testing.T) {
	a := assert.New(t, false)

	f, c := newFilter(true, "")
	a.Panic(func() { f.AddReason("name", nil) })
	a.Empty(c)

	f, c = newFilter(true, "")
	f.AddReason("name", localeutil.Phrase("reason"))
	a.NotEmpty(c["name"])

	f, c = newFilter(true, "")
	a.Panic(func() { f.AddReason("", localeutil.Phrase("reason")) })
	a.Empty(c)

	f, c = newFilter(true, "parent")
	f.AddReason("name", localeutil.Phrase("reason"))
	a.NotEmpty(c["parent.name"])

	f, c = newFilter(true, "parent")
	f.AddReason("", localeutil.Phrase("reason"))
	a.NotEmpty(c["parent"])

	f.AddReason("name", localeutil.Phrase("reason"))
	a.NotEmpty(c["parent"]).Empty(c["parent.name"])
}

func TestFilter_AddError(t *testing.T) {
	a := assert.New(t, false)

	f, c := newFilter(false, "")
	a.Panic(func() { f.AddError("name", nil) })
	a.Empty(c)

	f, c = newFilter(false, "")
	f.AddError("name", errors.New("error"))
	a.Equal(c, map[string][]localeutil.Stringer{
		"name": {localeutil.Phrase("error")},
	})
}

func TestFilter_When(t *testing.T) {
	a := assert.New(t, false)

	min18 := V2R(localeutil.Phrase("不能小于 18"), validators.GreatEqual(18))
	notEmpty := V2R(localeutil.Phrase("不能为空"), required[string])

	f, c := newFilter(false, "")
	obj := &object{}
	f.Apply("obj/age", &obj.Age, min18).
		When(func() bool { return obj.Age > 0 }, func(v *Filter) {
			v.Apply("obj/name", &obj.Name, notEmpty)
		})
	a.Equal(c, map[string][]localeutil.Stringer{
		"obj/age": {localeutil.Phrase("不能小于 18")},
	})

	f, c = newFilter(false, "")
	obj = &object{Age: 15}
	f.Apply("obj/age", &obj.Age, min18).
		When(func() bool { return obj.Age > 0 }, func(v *Filter) {
			v.Apply("obj/name", &obj.Name, notEmpty)
		})
	a.Equal(c, map[string][]localeutil.Stringer{
		"obj/age":  {localeutil.Phrase("不能小于 18")},
		"obj/name": {localeutil.Phrase("不能为空")},
	})
}
