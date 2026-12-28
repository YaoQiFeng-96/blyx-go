package game

import "testing"

func TestPrivilegeNormalDatasJSON(t *testing.T) {
	datas, err := parsePrivilegeNormalDatas(`{"3":{"id":3,"rewarded":true,"endTime":0},"1":{"id":1,"rewarded":false,"endTime":1700000000000}}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(datas) != 2 || !datas[3].Rewarded || datas[1].EndTime != 1700000000000 || datas[1].Rewarded {
		t.Fatalf("parsed datas = %+v", datas)
	}
	// Encoding keeps ascending numeric key order and Gson field order.
	want := `{"1":{"id":1,"rewarded":false,"endTime":1700000000000},"3":{"id":3,"rewarded":true,"endTime":0}}`
	if got := encodePrivilegeNormalDatas(datas); got != want {
		t.Fatalf("encode = %s, want %s", got, want)
	}
	if got := encodePrivilegeNormalDatas(nil); got != "{}" {
		t.Fatalf("encode empty = %s", got)
	}
	for _, raw := range []string{"", "{}", "null"} {
		got, err := parsePrivilegeNormalDatas(raw)
		if err != nil || len(got) != 0 {
			t.Fatalf("parsePrivilegeNormalDatas(%q) = %+v, %v", raw, got, err)
		}
	}
	if _, err := parsePrivilegeNormalDatas("{bad"); err == nil {
		t.Fatal("expected parse error for invalid JSON")
	}
	if _, err := parsePrivilegeNormalDatas(`{"x":{"id":1}}`); err == nil {
		t.Fatal("expected parse error for non-numeric key")
	}
}

func TestPrivilegeNormalModelHelpers(t *testing.T) {
	datas, err := parsePrivilegeNormalDatas(`{"2":{"id":2,"rewarded":false,"endTime":1000},"3":{"id":3,"rewarded":false,"endTime":0}}`)
	if err != nil {
		t.Fatal(err)
	}
	if !privilegeNormalHasExpPoolPrivilege(datas) {
		t.Fatal("datas[3] should enable salvage/drop/exp pool privileges")
	}
	if !privilegeNormalIsRecruitDiscount(datas, 999) {
		t.Fatal("datas[2] endTime 1000 > 999 should discount")
	}
	if privilegeNormalIsRecruitDiscount(datas, 1000) {
		t.Fatal("datas[2] endTime == now must not discount")
	}
	empty := map[int32]*privilegeNormalData{}
	if privilegeNormalHasExpPoolPrivilege(empty) || privilegeNormalIsRecruitDiscount(empty, 0) {
		t.Fatal("empty datas must not enable privileges")
	}
	// Permanent data (endTime 0) still counts for datas[3] but not recruit
	// discount (Java checks endTime > currMillis for id 2).
	perm, _ := parsePrivilegeNormalDatas(`{"2":{"id":2,"rewarded":false,"endTime":0},"3":{"id":3,"rewarded":false,"endTime":0}}`)
	if !privilegeNormalHasExpPoolPrivilege(perm) || privilegeNormalIsRecruitDiscount(perm, 0) {
		t.Fatal("permanent datas[2] must not discount, datas[3] still open")
	}
}
