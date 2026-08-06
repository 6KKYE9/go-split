package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 按行数把 lines 切成若干块
func splitByLines(lines []string, per int) [][]string {
	if per <= 0 {
		return [][]string{lines}
	}
	var chunks [][]string
	for i := 0; i < len(lines); i += per {
		end := i + per
		if end > len(lines) {
			end = len(lines)
		}
		chunks = append(chunks, lines[i:end])
	}
	return chunks
}

func writeChunks(base string, chunks [][]string, ext string) error {
	for i, c := range chunks {
		name := fmt.Sprintf("%s_%03d.%s", base, i+1, ext)
		f, err := os.Create(name)
		if err != nil {
			return err
		}
		w := bufio.NewWriter(f)
		for _, l := range c {
			fmt.Fprintln(w, l)
		}
		w.Flush()
		f.Close()
	}
	return nil
}

func main() {
	per := flag.Int("l", 100, "每块多少行")
	prefix := flag.String("o", "part", "输出文件前缀")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-split -l 100 输入文件.txt")
		os.Exit(2)
	}
	var lines []string
	for _, path := range args {
		f, err := os.Open(path)
		if err != nil {
			fmt.Printf("%s: 打不开 (%v)\n", path, err)
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		f.Close()
	}
	if len(lines) == 0 {
		fmt.Println("没有可读内容")
		return
	}
	chunks := splitByLines(lines, *per)
	ext := "txt"
	if len(args) > 0 {
		ext = strings.TrimPrefix(filepath.Ext(args[0]), ".")
		if ext == "" {
			ext = "txt"
		}
	}
	base := filepath.Join(".", *prefix)
	if err := writeChunks(base, chunks, ext); err != nil {
		fmt.Printf("写出失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("共 %d 行，拆成 %d 个文件\n", len(lines), len(chunks))
}
