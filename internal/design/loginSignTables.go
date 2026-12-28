package design

// ---------- D登录豪礼表_LoginGift / Q签到表_SignGift / VIP配置表_Vip ----------

// LoginGiftRow is one login-reward day (Java LoginGiftAbstractCache.
// LoginGiftCfg). The CSV "reward" column is a single reward ("1#300").
type LoginGiftRow struct {
	ID      int32
	Reward  []Item
	BigGift int32
}

// LoginGiftTable indexes LoginGift.csv by day id.
type LoginGiftTable struct {
	rows []*LoginGiftRow
	byID map[int32]*LoginGiftRow
}

func newLoginGiftTable(raw *Table) *LoginGiftTable {
	t := &LoginGiftTable{byID: make(map[int32]*LoginGiftRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &LoginGiftRow{
			ID:      r.Int32("id"),
			Reward:  r.Items("reward"),
			BigGift: r.Int32("bigGift"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *LoginGiftTable) All() []*LoginGiftRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of id or nil.
func (t *LoginGiftTable) Get(id int32) *LoginGiftRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// SignGiftRow is one sign-in day (Java SignGiftAbstractCache.SignGiftCfg).
type SignGiftRow struct {
	ID     int32
	Reward []Item
}

// SignGiftTable indexes SignGift.csv by day id.
type SignGiftTable struct {
	rows []*SignGiftRow
	byID map[int32]*SignGiftRow
}

func newSignGiftTable(raw *Table) *SignGiftTable {
	t := &SignGiftTable{byID: make(map[int32]*SignGiftRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &SignGiftRow{
			ID:     r.Int32("id"),
			Reward: r.Items("reward"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order (LoginSignService.doDailyReset uses its
// size).
func (t *SignGiftTable) All() []*SignGiftRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of id or nil (SignGiftCache.getOrNull).
func (t *SignGiftTable) Get(id int32) *SignGiftRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// VipRow is one VIP level (Java VipAbstractCache.VipCfg). The first CSV column
// is "level".
type VipRow struct {
	Level        int32
	NeedExp      int64
	Privilege    []Keyv
	Rewards      []Item
	CurrentPrice int32
}

// VipTable indexes Vip.csv by level.
type VipTable struct {
	rows []*VipRow
	byID map[int32]*VipRow
}

func newVipTable(raw *Table) *VipTable {
	t := &VipTable{byID: make(map[int32]*VipRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &VipRow{
			Level:        r.Int32("level"),
			NeedExp:      r.Int("needExp"),
			Privilege:    r.Keyvs("privilege"),
			Rewards:      r.Items("rewards"),
			CurrentPrice: r.Int32("currentPrice"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.Level] = row
	}
	return t
}

// All returns all rows in file order.
func (t *VipTable) All() []*VipRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of a VIP level or nil.
func (t *VipTable) Get(level int32) *VipRow {
	if t == nil {
		return nil
	}
	return t.byID[level]
}
