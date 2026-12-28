package game

import (
	"testing"

	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func TestRankTopListOrder(t *testing.T) {
	l := &rankTopList{}
	a := &store.Ranker{EntityID: 10, Score: 100, SubScore: 0, Time: 500}
	b := &store.Ranker{EntityID: 20, Score: 100, SubScore: 5, Time: 900}
	c := &store.Ranker{EntityID: 30, Score: 100, SubScore: 0, Time: 400}
	d := &store.Ranker{EntityID: 40, Score: 200, SubScore: 0, Time: 100}
	for _, r := range []*store.Ranker{a, b, c, d} {
		l.insert(r)
	}
	// score desc, subScore desc, time asc, entityId asc
	got := l.all()
	want := []int64{40, 20, 30, 10}
	for i, id := range want {
		if got[i].EntityID != id {
			t.Fatalf("order[%d] = %d, want %d", i, got[i].EntityID, id)
		}
	}
	if r := l.getRank(d); r != 1 {
		t.Fatalf("rank d = %d, want 1", r)
	}
	if r := l.getRank(a); r != 4 {
		t.Fatalf("rank a = %d, want 4", r)
	}
	if r := l.getRank(&store.Ranker{EntityID: 99, Score: 1}); r != 0 {
		t.Fatalf("missing rank = %d, want 0", r)
	}
	// delete old node, reinsert with a higher score
	if l.delete(a) != 1 {
		t.Fatalf("delete a failed")
	}
	a.Score = 300
	l.insert(a)
	if r := l.getRank(a); r != 1 {
		t.Fatalf("rank updated a = %d, want 1", r)
	}
	page := l.getElementsByRange(2, 3)
	if len(page) != 2 || page[0].EntityID != 40 || page[1].EntityID != 20 {
		t.Fatalf("range 2..3 = %+v", page)
	}
	if r := l.getElementsByRange(9, 12); len(r) != 0 {
		t.Fatalf("out of range = %+v", r)
	}
	l.clear()
	if len(l.all()) != 0 {
		t.Fatalf("clear failed")
	}
}

func TestRankJSON(t *testing.T) {
	if got := encodeRankTypeRewards(nil); got != "{}" {
		t.Fatalf("empty type rewards = %s", got)
	}
	in := map[int32]*rankRewardData{
		3: {RankType: 3, Rewards: []int32{2, 1}},
		1: {RankType: 1, Rewards: []int32{1}},
	}
	raw := encodeRankTypeRewards(in)
	if raw != `{"1":{"rankType":1,"rewards":[1]},"3":{"rankType":3,"rewards":[2,1]}}` {
		t.Fatalf("type rewards JSON = %s", raw)
	}
	out := parseRankTypeRewards(raw)
	if len(out) != 2 || out[3].Rewards[0] != 2 || out[3].Rewards[1] != 1 {
		t.Fatalf("parse type rewards = %+v", out)
	}
	if out := parseRankTypeRewards(""); len(out) != 0 {
		t.Fatalf("parse empty = %+v", out)
	}
	fr := map[int32]*rankFirstReach{
		2: {ID: 2, PlayerID: 100, Nick: "n", Time: 123, Head: "h"},
	}
	fraw := encodeRankFirstReachs(fr)
	if fraw != `{"2":{"id":2,"playerId":100,"nick":"n","time":123,"head":"h"}}` {
		t.Fatalf("first reach JSON = %s", fraw)
	}
	fout := parseRankFirstReachs(fraw)
	if fout[2] == nil || fout[2].PlayerID != 100 || fout[2].Nick != "n" {
		t.Fatalf("parse first reach = %+v", fout)
	}
}
