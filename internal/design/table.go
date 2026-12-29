package design

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Item is one "item#num" entry of a reward/cost CSV cell.
type Item struct {
	Item int32
	Num  int64
}

// Keyv is one "key#value" entry of a keyv/attr CSV cell.
type Keyv struct {
	Key   int32
	Value int64
}

// Table is one design CSV table exported by x1-excel-export.
//
// File layout:
//
//	row 0: "#name <TableName>", "#unique id", ...
//	row 1: column names (first column is "id")
//	row 2: column types (int, string, long, int[], keyv[], reward, cost, ...)
//	row 3: "*" / "S" flags
//	row 4: Chinese descriptions
//	row 5+: data rows
//
// Composite cells (reward/cost/keyv/attr) use "#" between fields of one object
// and "|" between objects; int[] uses "#" between elements (Java:
// X1SeparatorDesignParser fieldSeparator "#", objSeparator "|").
type Table struct {
	Name    string // table name, e.g. "BattleConst"
	File    string // source file path
	Columns []string
	Types   []string
	col     map[string]int
	Rows    []*Row
}

// Row is a single data row of a Table.
type Row struct {
	Table *Table
	Index int // 0-based index in Table.Rows
	Vals  []string
}

// FindTableFile locates the CSV file of a design table inside dir. Files are
// named "<prefix>_<Name>.csv" (e.g. "3常量表_BattleConst.csv"); a plain
// "<Name>.csv" is accepted as well. dir may also be a direct file path.
func FindTableFile(dir, name string) (string, error) {
	if st, err := os.Stat(dir); err == nil && !st.IsDir() {
		return dir, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		fn := e.Name()
		if !strings.HasSuffix(fn, ".csv") {
			continue
		}
		base := strings.TrimSuffix(fn, ".csv")
		if base == name || strings.HasSuffix(base, "_"+name) {
			return filepath.Join(dir, fn), nil
		}
	}
	return "", fmt.Errorf("design table %q not found in %s", name, dir)
}

// LoadTable reads one design CSV file.
func LoadTable(path string) (*Table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	headerIdx := -1
	for i, rec := range records {
		if len(rec) > 0 {
			v := strings.TrimSpace(strings.TrimPrefix(rec[0], "\ufeff"))
			// Equip.csv 的首列是 equipId（#unique equipId）；HandbookProcessor 首列是 level；
			// EvilType 首列是 identity（#unique identity）；PrivilegeBoost/PrivilegeBoostType
			// 首列是 type（#unique type）；ShopType 首列是 shopId（#unique shopId）；
			// HeroPrizedraw 首列是 quality（#unique quality）
			if v == "id" || v == "idx" || v == "equipId" || v == "level" || v == "identity" || v == "type" || v == "shopId" || v == "quality" || v == "times" {
				headerIdx = i
				break
			}
		}
	}
	if headerIdx < 0 {
		return nil, fmt.Errorf("%s: header row not found", path)
	}
	t := &Table{File: path, col: map[string]int{}}
	base := filepath.Base(path)
	t.Name = strings.TrimSuffix(base, ".csv")
	if i := strings.Index(t.Name, "_"); i >= 0 {
		t.Name = t.Name[i+1:]
	}
	for i, h := range records[headerIdx] {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))
		t.Columns = append(t.Columns, h)
		if _, dup := t.col[h]; !dup {
			t.col[h] = i
		}
	}
	if headerIdx+1 < len(records) {
		t.Types = records[headerIdx+1]
	}
	// header + types + flags + descriptions -> first data row is headerIdx+4
	for i := headerIdx + 4; i < len(records); i++ {
		rec := records[i]
		if blankRow(rec) {
			continue
		}
		first := strings.TrimSpace(rec[0])
		if first == "id" || first == "idx" || first == "equipId" || first == "level" || first == "identity" || first == "type" || first == "shopId" || first == "quality" {
			break // next concatenated table
		}
		if _, err := strconv.ParseInt(first, 10, 64); err != nil {
			break // footer or non-data row
		}
		t.Rows = append(t.Rows, &Row{Table: t, Index: len(t.Rows), Vals: rec})
	}
	return t, nil
}

func blankRow(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// HasColumn reports whether the table has the named column.
func (t *Table) HasColumn(name string) bool {
	if t == nil {
		return false
	}
	_, ok := t.col[name]
	return ok
}

// Col returns the index of a column, or -1 when absent.
func (t *Table) Col(name string) int {
	if t == nil {
		return -1
	}
	if i, ok := t.col[name]; ok {
		return i
	}
	return -1
}

// Len returns the number of data rows.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	return len(t.Rows)
}

func (r *Row) raw(col string) string {
	if r == nil || r.Table == nil {
		return ""
	}
	i := r.Table.Col(col)
	if i < 0 || i >= len(r.Vals) {
		return ""
	}
	return r.Vals[i]
}

// Str returns the trimmed string value of a column.
func (r *Row) Str(col string) string {
	return strings.TrimSpace(r.raw(col))
}

// Int returns an integer column (0 when empty or invalid).
func (r *Row) Int(col string) int64 {
	return parseInt(strings.TrimSpace(r.raw(col)))
}

// Int32 returns an int32 column.
func (r *Row) Int32(col string) int32 { return int32(r.Int(col)) }

// Float returns a float column.
func (r *Row) Float(col string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(r.raw(col)), 64)
	return f
}

// Bool returns a bool column ("1"/"true" are true).
func (r *Row) Bool(col string) bool {
	s := strings.ToLower(strings.TrimSpace(r.raw(col)))
	return s == "1" || s == "true"
}

// Ints returns an int[] column ("1#2#3").
func (r *Row) Ints(col string) []int64 {
	s := strings.TrimSpace(r.raw(col))
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "#")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		out = append(out, parseInt(strings.TrimSpace(p)))
	}
	return out
}

// Int32s returns an int[] column as int32 slice.
func (r *Row) Int32s(col string) []int32 {
	vals := r.Ints(col)
	if len(vals) == 0 {
		return nil
	}
	out := make([]int32, len(vals))
	for i, v := range vals {
		out[i] = int32(v)
	}
	return out
}

// Strs returns a string[] column ("A#B") split on "#", skipping empty parts
// (Java SeparatorDesignParser.parseList for String lists).
func (r *Row) Strs(col string) []string {
	s := strings.TrimSpace(r.raw(col))
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "#")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

// Keyvs returns a keyv / keyv[] / attr[] column ("k#v|k#v").
func (r *Row) Keyvs(col string) []Keyv {
	return parseKeyvs(r.raw(col))
}

// Items returns a reward / cost / reward[] / cost[] column ("item#num|item#num").
func (r *Row) Items(col string) []Item {
	kvs := parseKeyvs(r.raw(col))
	if len(kvs) == 0 {
		return nil
	}
	out := make([]Item, len(kvs))
	for i, kv := range kvs {
		out[i] = Item{Item: kv.Key, Num: kv.Value}
	}
	return out
}

func parseKeyvs(raw string) []Keyv {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	var out []Keyv
	for _, obj := range strings.Split(s, "|") {
		obj = strings.TrimSpace(obj)
		if obj == "" {
			continue
		}
		// Split on every '#': some design rows have a stray trailing '#' (e.g.
		// monster 7002001 attribute "202#1419#"); Java's CSV reader takes the
		// first two tokens, so ignore any extra parts.
		kv := strings.Split(obj, "#")
		var v int64
		if len(kv) > 1 {
			v = parseInt(strings.TrimSpace(kv[1]))
		}
		out = append(out, Keyv{Key: int32(parseInt(strings.TrimSpace(kv[0]))), Value: v})
	}
	return out
}

func parseInt(s string) int64 {
	if s == "" {
		return 0
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int64(f)
	}
	return 0
}
