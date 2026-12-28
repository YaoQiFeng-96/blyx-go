package design

// ---------- C充值商品表_RechargeProduct ----------

// RechargeProductRow is one recharge product config (Java
// RechargeProductAbstractCache.RechargeProductCfg).
type RechargeProductRow struct {
	ID           int32
	Name         string
	ProductType  int32
	ProductParam string
	Money        int64 // 金额单位分
	ProductCode  string
	Rewards      []Item
	FirstRewards []Item
	Noble        Item // 贵族经验奖励 (single reward, zero Item when empty)
	Describe     string
}

// RechargeProductTable indexes RechargeProduct.csv by id and by productType
// (file order, like Java #collector productType).
type RechargeProductTable struct {
	rows   []*RechargeProductRow
	byID   map[int32]*RechargeProductRow
	byType map[int32][]*RechargeProductRow
}

func newRechargeProductTable(raw *Table) *RechargeProductTable {
	t := &RechargeProductTable{
		byID:   map[int32]*RechargeProductRow{},
		byType: map[int32][]*RechargeProductRow{},
	}
	for _, r := range raw.Rows {
		var noble Item
		if items := r.Items("noble"); len(items) > 0 {
			noble = items[0]
		}
		row := &RechargeProductRow{
			ID:           r.Int32("id"),
			Name:         r.Str("name"),
			ProductType:  r.Int32("productType"),
			ProductParam: r.Str("productParam"),
			Money:        r.Int("money"),
			ProductCode:  r.Str("productCode"),
			Rewards:      r.Items("rewards"),
			FirstRewards: r.Items("firstRewards"),
			Noble:        noble,
			Describe:     r.Str("describe"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byType[row.ProductType] = append(t.byType[row.ProductType], row)
	}
	return t
}

// All returns all product rows in file order.
func (t *RechargeProductTable) All() []*RechargeProductRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the product config of id, or nil (Java getOrThrow when nil ->
// DESIGN_NOT_FOUND).
func (t *RechargeProductTable) Get(id int32) *RechargeProductRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// InProductType returns the products of a productType collector in file order
// (Java getInProductTypeCollector; ok=false mirrors DesignNotFound).
func (t *RechargeProductTable) InProductType(productType int32) ([]*RechargeProductRow, bool) {
	if t == nil {
		return nil, false
	}
	rows, ok := t.byType[productType]
	return rows, ok
}

// FindInProductType returns the products of a productType collector or nil
// (Java findInProductTypeCollector).
func (t *RechargeProductTable) FindInProductType(productType int32) []*RechargeProductRow {
	if t == nil {
		return nil
	}
	return t.byType[productType]
}
