package cmd

import (
	"fmt"
	"strings"

	"github.com/aiyyra/discord/framework"
)

func HelloCmd(ctx framework.Context) {
	fmt.Print("Hello World")
	temp := strings.Join(ctx.Args, " ")
	fmt.Println(temp)
}
