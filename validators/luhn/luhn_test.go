// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package luhn

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func TestValid(t *testing.T) {
	a := assert.New(t, false)

	a.True(Valid([]byte("6259650871772098"))).
		True(Valid([]byte("79927398713")))

	a.False(Valid([]byte("a79927398713"))).
		False(Valid([]byte("79927398710"))).
		False(Valid(nil)).
		False(Valid([]byte("")))
}

func TestBuild(t *testing.T) {
	a := assert.New(t, false)

	a.Equal("6259650871772098", string(Build([]byte("625965087177209"))))
	a.True(Valid(Build([]byte("625965087177209"))))

	v := Build([]byte("0"))
	a.Equal("00", string(v))
	a.True(Valid(v))
}
