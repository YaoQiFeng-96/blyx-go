package game

import "testing"

func TestSensitiveMatcher(t *testing.T) {
	m := newSensitiveMatcher([]string{"A", "AB", "ABC", "ABCD", "习", "习近", "习近平", "习近平A", "  ", "AB"})
	// longest word wins, scanning left to right
	if w, ok := m.has("ABCD 习近平"); !ok || w != "ABCD" {
		t.Fatalf("has(ABCD 习近平) = %q, %v; want ABCD", w, ok)
	}
	if w, ok := m.has("hello 习近平A!"); !ok || w != "习近平A" {
		t.Fatalf("has(hello 习近平A!) = %q, %v; want 习近平A", w, ok)
	}
	if w, ok := m.has("x习近平"); !ok || w != "习近平" {
		t.Fatalf("has(x习近平) = %q, %v; want 习近平", w, ok)
	}
	if w, ok := m.has("你好世界"); ok {
		t.Fatalf("has(你好世界) = %q, %v; want none", w, ok)
	}
	// content is trimmed before scanning
	if w, ok := m.has("  ABC  "); !ok || w != "ABC" {
		t.Fatalf("has(  ABC  ) = %q, %v; want ABC", w, ok)
	}
	// single-char words
	m2 := newSensitiveMatcher([]string{"禁"})
	if w, ok := m2.has("这是禁词"); !ok || w != "禁" {
		t.Fatalf("has(这是禁词) = %q, %v; want 禁", w, ok)
	}
	// duplicate suffixes are deduplicated
	m3 := newSensitiveMatcher([]string{"AB", "AB"})
	if len(m3.list["A"]) != 1 || m3.list["A"][0] != "B" {
		t.Fatalf("dedup list = %v", m3.list["A"])
	}
	if w, ok := (*sensitiveMatcher)(nil).has("anything"); ok {
		t.Fatalf("nil matcher matched %q", w)
	}
}
