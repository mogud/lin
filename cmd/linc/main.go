package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file>\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]
	
	// TODO: 实现编译器主流程
	// 1. 读取源文件
	// 2. 词法分析 (tokenizer)
	// 3. 语法分析 (parser)
	// 4. 语义分析
	// 5. 代码生成
	// 6. 错误处理 (diagnostic)
	
	fmt.Printf("Compiling %s...\n", filePath)
	fmt.Println("Compiler is not yet implemented.")
}
