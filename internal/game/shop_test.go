package game

import (
	"testing"
	"time"
)

func TestProductDetailJSON(t *testing.T) {
	products, err := parseProductDetail(`{"2":{"productId":2,"buyNum":1,"freeNum":0,"advNum":1},"1":{"productId":1,"buyNum":0,"freeNum":1,"advNum":0}}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 2 || products[1].FreeNum != 1 || products[2].BuyNum != 1 || products[2].AdvNum != 1 {
		t.Fatalf("parsed products = %+v", products)
	}
	want := `{"1":{"productId":1,"buyNum":0,"freeNum":1,"advNum":0},"2":{"productId":2,"buyNum":1,"freeNum":0,"advNum":1}}`
	if got := encodeProductDetail(products); got != want {
		t.Fatalf("encode = %s, want %s", got, want)
	}
	if got := encodeProductDetail(nil); got != "{}" {
		t.Fatalf("encode empty = %s", got)
	}
	for _, raw := range []string{"", "{}", "null"} {
		got, err := parseProductDetail(raw)
		if err != nil || len(got) != 0 {
			t.Fatalf("parseProductDetail(%q) = %+v, %v", raw, got, err)
		}
	}
	if _, err := parseProductDetail("{bad"); err == nil {
		t.Fatal("expected parse error for invalid JSON")
	}
}

func TestShopTimeHelpers(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	at := func(y int, m time.Month, d, hh, mm int) time.Time {
		return time.Date(y, m, d, hh, mm, 0, 0, cst)
	}
	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"late night", at(2026, 12, 28, 23, 30), at(2026, 12, 29, 5, 0)},
		{"before 5am", at(2026, 12, 28, 3, 0), at(2026, 12, 29, 5, 0)},
		{"month end", at(2026, 12, 31, 23, 59), at(2027, 1, 1, 5, 0)},
	}
	for _, c := range cases {
		if got := tomorrowOTime(c.now); !got.Equal(c.want) {
			t.Errorf("%s: tomorrowOTime(%v) = %v, want %v", c.name, c.now, got, c.want)
		}
	}
	nm := []struct {
		now  time.Time
		want time.Time
	}{
		{at(2026, 12, 28, 23, 30), at(2027, 1, 1, 5, 0)},
		{at(2027, 1, 31, 12, 0), at(2027, 2, 1, 5, 0)},
		{at(2027, 2, 1, 0, 0), at(2027, 3, 1, 5, 0)},
	}
	for _, c := range nm {
		if got := nextMonthOTime(c.now); !got.Equal(c.want) {
			t.Errorf("nextMonthOTime(%v) = %v, want %v", c.now, got, c.want)
		}
	}
}
