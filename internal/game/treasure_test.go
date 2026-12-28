package game

import (
	"testing"
	"time"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func TestParseTreasureData(t *testing.T) {
	td, err := parseTreasureData(`{"shopId":10007,"chooseReward":5801}`)
	if err != nil || td.ShopID != 10007 || td.ChooseReward != 5801 {
		t.Fatalf("parse = %+v err=%v", td, err)
	}
	td, err = parseTreasureData("")
	if err != nil || td.ShopID != 0 || td.ChooseReward != 0 {
		t.Fatalf("blank should default: %+v err=%v", td, err)
	}
	td, err = parseTreasureData("null")
	if err != nil || td.ShopID != 0 {
		t.Fatalf("null should default: %+v err=%v", td, err)
	}
	td, err = parseTreasureData(`{"shopId":10008}`)
	if err != nil || td.ShopID != 10008 || td.ChooseReward != 0 {
		t.Fatalf("missing chooseReward: %+v err=%v", td, err)
	}
	if _, err := parseTreasureData("{bad"); err == nil {
		t.Fatal("invalid json should fail")
	}
}

func TestTreasureDetailJSON(t *testing.T) {
	if got := encodeTreasureDetail(map[int32]int32{}); got != "{}" {
		t.Fatalf("empty encode = %q", got)
	}
	if got := encodeTreasureDetail(nil); got != "{}" {
		t.Fatalf("nil encode = %q", got)
	}
	m := parseTreasureDetail(`{"5602":1,"5601":2,"1":3}`)
	if len(m) != 3 || m[5601] != 2 || m[5602] != 1 || m[1] != 3 {
		t.Fatalf("parse = %+v", m)
	}
	if got := encodeTreasureDetail(m); got != `{"1":3,"5601":2,"5602":1}` {
		t.Fatalf("encode sorted = %q", got)
	}
	if got := parseTreasureDetail(""); len(got) != 0 {
		t.Fatalf("blank parse = %+v", got)
	}
	if got := parseTreasureDetail("bad"); len(got) != 0 {
		t.Fatalf("bad parse = %+v", got)
	}
}

func TestBuildPbTreasureShop(t *testing.T) {
	row := &store.Treasure{
		ShopID:                 10007,
		Period:                 1,
		ProductDetailJSON:      `{"5601":2,"1":1}`,
		LimitProductDetailJSON: `{"5609":4}`,
		NextReset:              time.UnixMilli(1798490000123),
	}
	shop := buildPbTreasureShop(row)
	if shop.ShopId != 10007 || shop.Period != 1 || shop.ResetTime != 1798490000123 {
		t.Fatalf("shop = %+v", shop)
	}
	want := []*pb.PbKeyV{{Key: 1, Value: 1}, {Key: 5601, Value: 2}, {Key: 5609, Value: 4}}
	if len(shop.Product) != len(want) {
		t.Fatalf("products = %+v", shop.Product)
	}
	for i, w := range want {
		if shop.Product[i].GetKey() != w.Key || shop.Product[i].GetValue() != w.Value {
			t.Fatalf("product[%d] = %+v want %+v", i, shop.Product[i], w)
		}
	}
}
