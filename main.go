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
	per := flag.Int("l", 100, "每块多少行（和 -b 二选一）")
	prefix := flag.String("o", "part", "输出文件前缀")
	byBytes := flag.Int("b", 0, "改成按字节数切块，比如 -b 1048576 表示每块 1MB")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-split -l 100 输入.txt   或   go-split -b 1048576 输入.txt")
		os.Exit(2)
	}

	if *byBytes > 0 {
		total, n, err := splitByBytes(args, *byBytes, *prefix)
		if err != nil {
			fmt.Printf("拆分失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("共 %d 字节，拆成 %d 个文件\n", total, n)
		return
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

// splitByBytes 按字节大小把输入文件切块，每块独立成文件
// 返回总字节数和生成文件数
func splitByBytes(paths []string, size int, prefix string) (int64, int, error) {
	var total int64
	var n int
	part := 0
	var f *os.File
	var w *bufio.Writer
	flush := func() error {
		if f != nil {
			w.Flush()
			f.Close()
			f = nil
		}
		return nil
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return total, n, err
		}
		total += int64(len(data))
		for off := 0; off < len(data); off += size {
			end := off + size
			if end > len(data) {
				end = len(data)
			}
			part++
			name := fmt.Sprintf("%s_%03d", prefix, part)
			f, err = os.Create(name)
			if err != nil {
				return total, n, err
			}
			w = bufio.NewWriter(f)
			if _, err := w.Write(data[off:end]); err != nil {
				flush()
				return total, n, err
			}
			w.Flush()
			f.Close()
			f = nil
			n++
		}
	}
	_ = flush
	return total, n, nil
}
