package design

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadNameRandom(t *testing.T) {
	dir := t.TempDir()
	content := "\"#name NameRandom \",\"#unique id\",\"#collector sex type\",\"#collector type\",\"\"\n" +
		"\"id\",\"sex\",\"type\",\"name\",\"en\"\n" +
		"\"int\",\"int\",\"int\",\"string\",\"string\"\n" +
		"\"*\",\"*\",\"*\",\"*\",\"*\"\n" +
		"\"序号\",\"性别\",\"类型\",\"字库\",\"英文字库\"\n" +
		"\"1\",\"1\",\"1\",\"左\",\"\"\n" +
		"\"2\",\"1\",\"1\",\"张\",\"\"\n" +
		"\"3\",\"1\",\"2\",\"三\",\"\"\n" +
		"\"4\",\"2\",\"1\",\"李\",\"\"\n" +
		"\"5\",\"2\",\"2\",\"四\",\"\"\n"
	if err := os.WriteFile(filepath.Join(dir, nameRandomFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	nr, err := LoadNameRandom(dir)
	if err != nil {
		t.Fatalf("LoadNameRandom: %v", err)
	}
	for i := 0; i < 20; i++ {
		got, err := nr.Generate("cn", 1)
		if err != nil {
			t.Fatalf("Generate sex=1: %v", err)
		}
		if got != "左三" && got != "张三" {
			t.Fatalf("unexpected name for sex=1: %q", got)
		}
		got2, err := nr.Generate("cn", 2)
		if err != nil {
			t.Fatalf("Generate sex=2: %v", err)
		}
		if got2 != "李四" {
			t.Fatalf("unexpected name for sex=2: %q", got2)
		}
	}
}
