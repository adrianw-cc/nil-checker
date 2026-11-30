package main

import (
	"fmt"

	"github.com/samber/lo"
)

type Bar struct{}

func NilBar() *Bar {
	return nil
}

// this is main runner again
func main() {
	bar := NilBar()

	fmt.Println(lo.Ternary(bar == nil, Bar{}, *bar)) // nilness not raise error, nilaway raise error
}
