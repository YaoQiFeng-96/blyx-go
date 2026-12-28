// Package design loads game design tables (x1-config CSV) on demand.
//
// The Java server auto-generates cache classes for ~hundreds of CSV tables
// (x1-design). The Go rewrite loads them lazily, table by table; this file
// ports the first one: M名字随机_NameRandom.csv (NameRandomCache).
package design

import (
	"encoding/csv"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const nameRandomFile = "M名字随机_NameRandom.csv"

// NameRandom ports x1-design NameRandomCache.
type NameRandom struct {
	// sex -> type (1=姓, 2=名) -> names
	names map[int]map[int][]string
	en    map[int]map[int][]string
}

// LoadNameRandom loads M名字随机_NameRandom.csv from a directory or file path.
func LoadNameRandom(path string) (*NameRandom, error) {
	if path == "" {
		return nil, fmt.Errorf("empty csv path")
	}
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		path = filepath.Join(path, nameRandomFile)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	nr := &NameRandom{
		names: map[int]map[int][]string{},
		en:    map[int]map[int][]string{},
	}
	// Layout: header row ("id","sex","type","name","en"), then 3 metadata rows
	// (types, "*", Chinese labels), then data rows.
	headerIdx := -1
	for i, row := range rows {
		if len(row) > 0 && strings.TrimSpace(row[0]) == "id" {
			headerIdx = i
			break
		}
	}
	if headerIdx < 0 {
		return nil, fmt.Errorf("%s: header row not found", path)
	}
	for _, row := range rows[headerIdx+4:] {
		if len(row) < 4 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(row[0]))
		if err != nil {
			continue // next table or footer
		}
		_ = id
		sex, err1 := strconv.Atoi(strings.TrimSpace(row[1]))
		typ, err2 := strconv.Atoi(strings.TrimSpace(row[2]))
		if err1 != nil || err2 != nil {
			continue
		}
		name := strings.TrimSpace(row[3])
		en := ""
		if len(row) > 4 {
			en = strings.TrimSpace(row[4])
		}
		add(nr.names, sex, typ, name)
		if en != "" {
			add(nr.en, sex, typ, en)
		}
	}
	if len(nr.names) == 0 {
		return nil, fmt.Errorf("%s: no name rows parsed", path)
	}
	return nr, nil
}

func add(m map[int]map[int][]string, sex, typ int, v string) {
	if v == "" {
		return
	}
	byType := m[sex]
	if byType == nil {
		byType = map[int][]string{}
		m[sex] = byType
	}
	byType[typ] = append(byType[typ], v)
}

// Generate mirrors NameRandomCache.generationRandomName(language, sex).
// sex: 1 or 2 (anything else falls back to 1).
func (n *NameRandom) Generate(language string, sex int) (string, error) {
	if n == nil {
		return "", fmt.Errorf("nil NameRandom")
	}
	if sex != 1 && sex != 2 {
		sex = 1
	}
	pick := func(m map[int]map[int][]string, typ int) (string, error) {
		byType := m[sex]
		if byType == nil {
			return "", fmt.Errorf("no name entries for sex %d", sex)
		}
		list := byType[typ]
		if len(list) == 0 {
			return "", fmt.Errorf("no name entries for sex %d type %d", sex, typ)
		}
		return list[rand.IntN(len(list))], nil
	}
	if language == "en" {
		first, err := pick(n.en, 1)
		if err != nil {
			return "", err
		}
		second, err := pick(n.en, 2)
		if err != nil {
			return "", err
		}
		return first + second, nil
	}
	first, err := pick(n.names, 1)
	if err != nil {
		return "", err
	}
	second, err := pick(n.names, 2)
	if err != nil {
		return "", err
	}
	return first + second, nil
}
