package game

import (
	"testing"

	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

func TestRecruitSlotsJSON(t *testing.T) {
	if got := encodeRecruitSlots(nil); got != "[]" {
		t.Fatalf("encode empty = %q", got)
	}
	slots := []*recruitSlot{
		{Identity: 1020001, Fragment: 5, Weight: 10000, Score: 20, Multiple: 1, Crit: true, Take: false},
		{Identity: 1030007, Fragment: 30, Weight: 80, Score: 5, Multiple: 3, Crit: false, Take: true},
	}
	want := `[{"identity":1020001,"fragment":5,"weight":10000,"score":20,"multiple":1,"crit":true,"take":false},` +
		`{"identity":1030007,"fragment":30,"weight":80,"score":5,"multiple":3,"crit":false,"take":true}]`
	got := encodeRecruitSlots(slots)
	if got != want {
		t.Fatalf("encode = %s, want %s", got, want)
	}
	parsed := parseRecruitSlots(want)
	if len(parsed) != 2 || parsed[0].Identity != 1020001 || parsed[0].Fragment != 5 || parsed[0].Weight != 10000 ||
		parsed[0].Score != 20 || parsed[0].Multiple != 1 || !parsed[0].Crit || parsed[0].Take {
		t.Fatalf("parsed[0] = %+v", parsed[0])
	}
	if parsed[1].Take != true || parsed[1].Multiple != 3 || parsed[1].Crit != false || parsed[1].Score != 5 {
		t.Fatalf("parsed[1] = %+v", parsed[1])
	}
	if len(parseRecruitSlots("")) != 0 || len(parseRecruitSlots("null")) != 0 || len(parseRecruitSlots("not json")) != 0 {
		t.Fatalf("invalid slots should yield empty list")
	}
}

func TestRecruitDrawNumsJSON(t *testing.T) {
	if got := encodeRecruitDrawNums(nil); got != "{}" {
		t.Fatalf("encode empty = %q", got)
	}
	nums := map[int32]int32{1040010: 2, 1040001: 1, 1004: 0}
	want := `{"1004":0,"1040001":1,"1040010":2}`
	if got := encodeRecruitDrawNums(nums); got != want {
		t.Fatalf("encode = %s, want %s", got, want)
	}
	parsed := parseRecruitDrawNums(want)
	if len(parsed) != 3 || parsed[1004] != 0 || parsed[1040001] != 1 || parsed[1040010] != 2 {
		t.Fatalf("parsed = %+v", parsed)
	}
	if m := parseRecruitDrawNums(""); len(m) != 0 {
		t.Fatalf("parse empty = %+v", m)
	}
	if m := parseRecruitDrawNums("bad"); len(m) != 0 {
		t.Fatalf("parse invalid = %+v", m)
	}
}

func TestRefreshTypeParse(t *testing.T) {
	for code := int32(1); code <= 6; code++ {
		if got, ok := parseRefreshType(code); !ok || got != code {
			t.Fatalf("parseRefreshType(%d) = %d ok=%v", code, got, ok)
		}
	}
	for _, code := range []int32{0, 7, -1} {
		if _, ok := parseRefreshType(code); ok {
			t.Fatalf("parseRefreshType(%d) should be invalid", code)
		}
	}
	for code := int32(1); code <= 4; code++ {
		if !isRefreshCountHand(code) {
			t.Fatalf("isRefreshCountHand(%d) = false", code)
		}
	}
	for _, code := range []int32{5, 6} {
		if isRefreshCountHand(code) {
			t.Fatalf("isRefreshCountHand(%d) = true", code)
		}
	}
}

func TestResetSameGroupDrawNum(t *testing.T) {
	cfgList := []*design.DrawRateRow{
		{ID: 1, Group: 4, DrawID: 1040004, Weight: 20, DrawMayme: 50, DrawMust: 500},
		{ID: 2, Group: 4, DrawID: 1040005, Weight: 20, DrawMayme: 50, DrawMust: 500},
		{ID: 3, Group: 5, DrawID: 1040007, Weight: 160},
		{ID: 4, Group: 1, DrawID: 1040001, Weight: 20, DrawMayme: 30, DrawMust: 80},
	}
	drawNums := map[int32]int32{1040004: 3, 1040005: 5, 1040007: 1, 1040001: 2}
	// cfg without drawMayme/drawMust: no reset
	resetSameGroupDrawNum(drawNums, cfgList[2], cfgList)
	if drawNums[1040004] != 3 || drawNums[1040005] != 5 || drawNums[1040007] != 1 {
		t.Fatalf("no reset expected: %+v", drawNums)
	}
	// cfg with counters: only same group drawIds reset
	resetSameGroupDrawNum(drawNums, cfgList[0], cfgList)
	if drawNums[1040004] != 0 || drawNums[1040005] != 0 || drawNums[1040007] != 1 || drawNums[1040001] != 2 {
		t.Fatalf("same group reset mismatch: %+v", drawNums)
	}
}

func TestRandomDropRecruitSlot(t *testing.T) {
	if randomDropRecruitSlot(nil) != nil {
		t.Fatalf("empty should be nil")
	}
	slots := []*recruitSlot{
		{Identity: 1020001, Weight: 0},
		{Identity: 1030007, Weight: 10000},
		{Identity: 1040001, Weight: 0},
	}
	for i := 0; i < 50; i++ {
		if got := randomDropRecruitSlot(slots); got == nil || got.Identity != 1030007 {
			t.Fatalf("drop = %+v", got)
		}
	}
	if got := randomDropDrawRate([]*design.DrawRateRow{{DrawID: 1, Weight: 0}, {DrawID: 2, Weight: 30}}); got == nil || got.DrawID != 2 {
		t.Fatalf("draw rate drop = %+v", got)
	}
}
