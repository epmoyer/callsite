# callsite

`callsite` is a tiny, dependency-free Go package for capturing call-site
context — file name, line number, and function name — and prefixing it onto
formatted strings and errors.

It's handy for log and error messages that automatically identify where in
the source they were generated, without hand-writing that information at each
call site.

## Install

```sh
go get github.com/epmoyer/callsite
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/epmoyer/callsite"
)

func main() {
	// SprintfContext prefixes the formatted string with the caller's context.
	msg := callsite.SprintfContext("loaded %d records", 3)
	fmt.Println(msg)
	// e.g. main.go:13:main.main()::loaded 3 records

	// ErrorfContext does the same, returning an error.
	err := callsite.ErrorfContext("could not open %q", "config.json")
	fmt.Println(err)
	// e.g. main.go:18:main.main()::could not open "config.json"

	// CurrentFunctionName returns the fully-qualified name of the caller.
	fmt.Println(callsite.CurrentFunctionName())
	// e.g. main.main()
}
```

The context prefix has the form:

```
file.go:<line>:<package>.<Function>()::
```

## API

| Function | Description |
| --- | --- |
| `SprintfContext(format string, a ...interface{}) string` | Like `fmt.Sprintf`, but the result is prefixed with the caller's call-site context. |
| `ErrorfContext(format string, a ...interface{}) error` | Like `SprintfContext`, but returns an `error`. |
| `CurrentFunctionName() string` | Returns the fully-qualified name of the calling function, suffixed with `()`. |

## License

[MIT](LICENSE.md)
