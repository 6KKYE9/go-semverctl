package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法:")
		fmt.Println("  go-semverctl bump <major|minor|patch> <版本>")
		fmt.Println("  go-semverctl cmp <版本A> <版本B>")
		fmt.Println("  go-semverctl valid <版本>")
		os.Exit(2)
	}
	cmd := os.Args[1]
	switch cmd {
	case "bump":
		if len(os.Args) < 4 {
			fmt.Println("bump 需要 kind 和版本")
			os.Exit(2)
		}
		ver, err := Parse(os.Args[3])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(ver.Bump(os.Args[2]))
	case "cmp":
		if len(os.Args) < 4 {
			fmt.Println("cmp 需要两个版本")
			os.Exit(2)
		}
		a, err := Parse(os.Args[2])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		b, err := Parse(os.Args[3])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(Compare(a, b))
	case "valid":
		if _, err := Parse(os.Args[2]); err != nil {
			fmt.Printf("不合法: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("ok")
	default:
		fmt.Printf("未知命令 %q\n", cmd)
		os.Exit(2)
	}
}
