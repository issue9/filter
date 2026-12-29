# filter

[![Go](https://github.com/issue9/filter/workflows/Test/badge.svg)](https://github.com/issue9/filter/actions?query=workflow%3ATest)
![License](https://img.shields.io/github/license/issue9/filter)
[![Go version](https://img.shields.io/github/go-mod/go-version/issue9/filter)](https://golang.org)
[![codecov](https://codecov.io/gh/issue9/filter/branch/master/graph/badge.svg)](https://codecov.io/gh/issue9/filter)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/issue9/filter)](https://pkg.go.dev/github.com/issue9/filter)

`filter` 可用于修正数据、验证数据，并收集验证错误：

```go
package main

import (
	"fmt"

	"github.com/issue9/filter"
	"github.com/issue9/filter/sanitizers"
	"github.com/issue9/filter/validators"
	"github.com/issue9/localeutil"
)

type User struct {
	Name string
	Age  int
}

func main() {
	user := User{Name: " Alice ", Age: 16}

	reasons, collect := filter.CreateMapCollector()
	f := filter.New("user", false, collect)
	defer f.Free()

	f.Sanitize(&user.Name, sanitizers.Trim)
	f.Valid("name", user.Name, validators.Not[string](validators.Empty), localeutil.Phrase("不能为空"))
	f.Valid("age", user.Age, validators.GreatEqual(18), localeutil.Phrase("年龄不能小于 18"))

	fmt.Println(user.Name) // Alice
	if f.HasError() {
		fmt.Print(reasons.Error())
	}
}
```

`filter.New` 的第一个参数是字段名前缀，第二个参数 `exitOnError` 为 `false` 时会继续检查并收集错误；设为 `true` 则在出现错误后停止后续操作。`Filter` 由池分配，使用后须调用 `Free()` 归还（可重复调用），释放后不得再访问该对象。上例的错误输出为：

```text
user.age:年龄不能小于 18
```

- `Valid`、`ValidSlice` 和 `ValidMap` 用于验证值、切片或映射。
- `Sanitize`、`SanitizeSlice` 和 `SanitizeMap` 用于修正值；修正器按传入顺序执行。
- `Apply`、`ApplySlice` 和 `ApplyMap` 可对值应用组合规则。可用 `filter.S2R` 将修正器、`filter.V2R` 将验证器转换为规则；同一字段的规则按传入顺序执行。

错误信息以字段名为键保存在 `filter.Map` 中。若需本地化输出，可调用 `reasons.LocaleString(printer)`，传入 `localeutil.Printer`；调用 `reasons.Error()` 则使用默认文本。

## 版权

本项目采用 [MIT](https://opensource.org/licenses/MIT) 开源授权许可证，完整的授权说明可在 [LICENSE](LICENSE) 文件中找到。
