// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package filter

import (
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/localeutil"
)

var (
	_ error               = Map{}
	_ localeutil.Appender = Map{}
)

func TestCreateMapCollector(t *testing.T) {
	a := assert.New(t, false)

	m, c := CreateMapCollector()
	a.NotNil(m).
		NotNil(c).
		Empty(m)

	r1 := localeutil.Phrase("reason1")
	r2 := localeutil.Phrase("reason2")
	r3 := localeutil.Phrase("reason3")

	c("name1", r1)
	a.Equal(m, map[string][]localeutil.Stringer{"name1": {r1}})

	c("name1", r2)
	a.Equal(m, map[string][]localeutil.Stringer{"name1": {r1, r2}})

	c("name2", r2)
	a.Equal(m, map[string][]localeutil.Stringer{
		"name1": {r1, r2},
		"name2": {r2},
	})

	c("name2", r3)
	a.Equal(m, map[string][]localeutil.Stringer{
		"name1": {r1, r2},
		"name2": {r2, r3},
	})
}

func TestCollectors(t *testing.T) {
	t.Run("多个", func(t *testing.T) {
		a := assert.New(t, false)

		m1, c1 := CreateMapCollector()
		m2, c2 := CreateMapCollector()
		reason := localeutil.Phrase("reason")

		Collectors(c1, c2)("name", reason)

		expected := map[string][]localeutil.Stringer{"name": {reason}}
		a.Equal(m1, expected).Equal(m2, expected)
	})

	t.Run("无", func(t *testing.T) {
		Collectors()("name", localeutil.Phrase("reason"))
	})
}

func TestMap(t *testing.T) {
	t.Run("Error", func(t *testing.T) {
		a := assert.New(t, false)
		m, c := CreateMapCollector()
		a.Empty(m.Error())

		r1 := localeutil.Phrase("reason1")
		c("name1", r1)
		c("name1", r1)
		a.Equal(m.Error(), "name1:reason1;reason1;\n")

		r2 := localeutil.Phrase("reason2")
		c("name2", r2)
		a.Equal(m.Error(), "name1:reason1;reason1;\nname2:reason2;\n")
	})
}
