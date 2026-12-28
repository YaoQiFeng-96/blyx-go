package game

import "testing"

func TestParseEncodeRechargeBuyProducts(t *testing.T) {
	if got := encodeRechargeBuyProducts(nil); got != "[]" {
		t.Fatalf("encode nil = %q", got)
	}
	if got := encodeRechargeBuyProducts([]int32{11001, 1001, 1001, 1002}); got != "[1001,1002,11001]" {
		t.Fatalf("encode = %q", got)
	}
	ids := parseRechargeBuyProducts("[1001, 1002, 11001]")
	if len(ids) != 3 || ids[0] != 1001 || ids[1] != 1002 || ids[2] != 11001 {
		t.Fatalf("parse = %+v", ids)
	}
	if got := parseRechargeBuyProducts(""); got != nil {
		t.Fatalf("parse empty = %+v", got)
	}
	if got := parseRechargeBuyProducts("null"); got != nil {
		t.Fatalf("parse null = %+v", got)
	}
	if got := parseRechargeBuyProducts("not json"); got != nil {
		t.Fatalf("parse invalid = %+v", got)
	}
}

func TestRechargeExtraEncodeAndSign(t *testing.T) {
	sign := rechargeExtraSign(1001, "R1", 600, "open1", 12345, "xiugouyouxi2023")
	if sign != "91efd7befb10aa1b4d94fd1dcde579ae" {
		t.Fatalf("sign = %s", sign)
	}
	extra := rechargeExtra{
		ProductID: 1001,
		OrderID:   "R1",
		Money:     600,
		OpenID:    "open1",
		PlayerID:  12345,
		Sign:      sign,
		Level:     3,
	}
	want := "productId=1001#orderId=R1#money=600#openId=open1#playerId=12345#sign=91efd7befb10aa1b4d94fd1dcde579ae#level=3"
	if got := extra.encode(); got != want {
		t.Fatalf("encode = %q want %q", got, want)
	}
}
