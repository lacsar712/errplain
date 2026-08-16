package main

import (
	"fmt"
	"example.com/errplain/internal/wrap"
)

func main() { fmt.Println(wrap.Annotate(wrap.ErrDenied, "auth")) }
