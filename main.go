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

// 单独拆出来，是为了让 Flush/Close 的错误能被真正返回。
// 之前一路丢弃返回值，磁盘满或写失败时会悄悄留下残缺的块文件。
func writeOneChunk(name string, lines []string) (err error) {
	f, cerr := os.Create(name)
	if cerr != nil {
		return cerr
	}
	defer func() {
		if e := f.Close(); e != nil && err == nil {
			err = e
		}
	}()
	w := bufio.NewWriter(f)
	for _, l := range lines {
		if _, e := fmt.Fprintln(w, l); e != nil {
			return e
		}
	}
	return w.Flush()
}

func writeChunks(base string, chunks [][]string, ext string) error {
	for i, c := range chunks {
		name := fmt.Sprintf("%s_%03d.%s", base, i+1, ext)
		if err := writeOneChunk(name, c); err != nil {
			return fmt.Errorf("写 %s: %w", name, err)
		}
	}
	return nil
}

func main() {
	per := flag.Int("l", 100, "每块多少行（和 -b 二选一）")
	prefix := flag.String("o", "part", "输出文件前缀（或目录，-keep 时用首个文件名）")
	byBytes := flag.Int("b", 0, "改成按字节数切块，比如 -b 1048576 表示每块 1MB")
	suffix := flag.String("suffix", "", "自定义输出文件扩展名，比如 -suffix part")
	keepName := flag.Bool("keep", false, "用首个输入文件名（不含扩展名）做前缀，而不是默认的 part")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-split -l 100 输入.txt   或   go-split -b 1048576 输入.txt")
		os.Exit(2)
	}

	// 决定输出文件名前缀
	outPrefix := *prefix
	if *keepName {
		outPrefix = strings.TrimSuffix(filepath.Base(args[0]), filepath.Ext(args[0]))
	}
	// 如果 -o 看起来像目录（以分隔符结尾或已存在目录），把文件放进去
	baseDir := "."
	if info, err := os.Stat(*prefix); err == nil && info.IsDir() {
		baseDir = *prefix
		outPrefix = "part"
		if *keepName {
			outPrefix = strings.TrimSuffix(filepath.Base(args[0]), filepath.Ext(args[0]))
		}
	}

	if *byBytes > 0 {
		total, n, err := splitByBytes(args, *byBytes, filepath.Join(baseDir, outPrefix), *suffix)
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
		// 超过 1MB 的单行会让 Scan 提前停下，不查这个就等于悄悄丢内容
		if err := sc.Err(); err != nil {
			f.Close()
			fmt.Fprintf(os.Stderr, "%s: 读取中断 (%v)\n", path, err)
			os.Exit(1)
		}
		f.Close()
	}
	if len(lines) == 0 {
		fmt.Println("没有可读内容")
		return
	}
	chunks := splitByLines(lines, *per)
	ext := *suffix
	if ext == "" {
		ext = "txt"
		if len(args) > 0 {
			e := strings.TrimPrefix(filepath.Ext(args[0]), ".")
			if e != "" {
				ext = e
			}
		}
	}
	base := filepath.Join(baseDir, outPrefix)
	if err := writeChunks(base, chunks, ext); err != nil {
		fmt.Printf("写出失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("共 %d 行，拆成 %d 个文件\n", len(lines), len(chunks))
}

// splitByBytes 按字节大小把输入文件切块，每块独立成文件
// 返回总字节数和生成文件数
func splitByBytes(paths []string, size int, prefix, suffix string) (int64, int, error) {
	if suffix == "" {
		suffix = "bin"
	}
	var total int64
	var n int
	part := 0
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
			name := fmt.Sprintf("%s_%03d.%s", prefix, part, suffix)
			if err := writeOneBlock(name, data[off:end]); err != nil {
				return total, n, fmt.Errorf("写 %s: %w", name, err)
			}
			n++
		}
	}
	return total, n, nil
}

func writeOneBlock(name string, b []byte) (err error) {
	f, cerr := os.Create(name)
	if cerr != nil {
		return cerr
	}
	defer func() {
		if e := f.Close(); e != nil && err == nil {
			err = e
		}
	}()
	if _, e := f.Write(b); e != nil {
		return e
	}
	return nil
}
