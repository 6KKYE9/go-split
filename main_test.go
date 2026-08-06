package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSplitByLines(t *testing.T) {
	lines := []string{"1", "2", "3", "4", "5"}
	got := splitByLines(lines, 2)
	if len(got) != 3 {
		t.Fatalf("应拆成 3 块，实际 %d", len(got))
	}
	if len(got[0]) != 2 || len(got[2]) != 1 {
		t.Fatalf("分块大小不对: %#v", got)
	}
}

func TestSplitByLinesZero(t *testing.T) {
	lines := []string{"a", "b"}
	got := splitByLines(lines, 0)
	if len(got) != 1 || len(got[0]) != 2 {
		t.Fatalf("per<=0 应整块返回: %#v", got)
	}
}

func TestSplitByBytes(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "big.bin")
	os.WriteFile(in, []byte("0123456789"), 0644)
	total, n, err := splitByBytes([]string{in}, 4, filepath.Join(dir, "part"))
	if err != nil {
		t.Fatal(err)
	}
	if total != 10 {
		t.Fatalf("总字节应为 10，实际 %d", total)
	}
	if n != 3 { // 4+4+2
		t.Fatalf("应拆成 3 块，实际 %d", n)
	}
}
