package game

import (
	"testing"

	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

func TestFirstRechargeDatasJSON(t *testing.T) {
	if got := encodeFirstRechargeDatas(nil); got != "{}" {
		t.Fatalf("encode empty = %q", got)
	}
	datas := map[int32]*firstRechargeData{
		10002: {RechargeID: 10002, RewardDay: 2, CanTakeDay: 3},
		10001: {RechargeID: 10001, RewardDay: 1, CanTakeDay: 1},
	}
	want := `{"10001":{"rechargeId":10001,"rewardDay":1,"canTakeDay":1},"10002":{"rechargeId":10002,"rewardDay":2,"canTakeDay":3}}`
	if got := encodeFirstRechargeDatas(datas); got != want {
		t.Fatalf("encode = %s, want %s", got, want)
	}
	parsed, err := parseFirstRechargeDatas(want)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(parsed) != 2 || parsed[10001].RewardDay != 1 || parsed[10002].CanTakeDay != 3 {
		t.Fatalf("parsed = %+v", parsed)
	}
	if parsed[10001].RechargeID != 10001 {
		t.Fatalf("parsed rechargeId = %d", parsed[10001].RechargeID)
	}
	for _, raw := range []string{"", "null"} {
		m, err := parseFirstRechargeDatas(raw)
		if err != nil || len(m) != 0 {
			t.Fatalf("parse %q = %+v err=%v", raw, m, err)
		}
	}
	if _, err := parseFirstRechargeDatas("not json"); err == nil {
		t.Fatalf("parse invalid should fail")
	}
}

func TestDayRechargeProductsJSON(t *testing.T) {
	if got := encodeDayRechargeProducts(nil); got != "[]" {
		t.Fatalf("encode empty = %q", got)
	}
	if got := encodeDayRechargeProducts([]int32{}); got != "[]" {
		t.Fatalf("encode empty slice = %q", got)
	}
	if got := encodeDayRechargeProducts([]int32{4005, 4004}); got != "[4005,4004]" {
		t.Fatalf("encode order = %q", got)
	}
	ids, err := parseDayRechargeProducts("[4004, 4005]")
	if err != nil || len(ids) != 2 || ids[0] != 4004 || ids[1] != 4005 {
		t.Fatalf("parse = %+v err=%v", ids, err)
	}
	for _, raw := range []string{"", "null"} {
		ids, err := parseDayRechargeProducts(raw)
		if err != nil || len(ids) != 0 {
			t.Fatalf("parse %q = %+v err=%v", raw, ids, err)
		}
	}
	if _, err := parseDayRechargeProducts("{"); err == nil {
		t.Fatalf("parse invalid should fail")
	}
}

func TestDayRechargeProductParam(t *testing.T) {
	if n, err := dayRechargeProductParam(&design.RechargeProductRow{ProductParam: "1"}); err != nil || n != 1 {
		t.Fatalf("param 1 = %d err=%v", n, err)
	}
	if n, err := dayRechargeProductParam(&design.RechargeProductRow{ProductParam: "0"}); err != nil || n != 0 {
		t.Fatalf("param 0 = %d err=%v", n, err)
	}
	if _, err := dayRechargeProductParam(&design.RechargeProductRow{ProductParam: ""}); err == nil {
		t.Fatalf("param empty should fail")
	} else if be, ok := err.(*bizerr.Error); !ok || be.Code != bizerr.RequestFailed {
		t.Fatalf("param empty err = %v", err)
	}
}
