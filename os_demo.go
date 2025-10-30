package main

import (
	"fmt"
	"os"
)

func main2() {
	fmt.Println("命令行参数:", os.Args)
	home, _ := os.UserHomeDir()
	fmt.Println("主目录:", home)

	err := os.WriteFile("hello.txt", []byte("Hi!"), 0o644)
	if err != nil {
		fmt.Println("写文件错误:", err)
		os.Exit(1)
	}

	data, _ := os.ReadFile("hello.txt")
	fmt.Println("读取内容:", string(data))
}
