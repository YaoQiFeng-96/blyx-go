package design

// ---------- S商店类型_ShopType ----------

// ShopTypeRow is one shop type config (first column shopId).
type ShopTypeRow struct {
	ShopID    int32
	ShopName  string
	ResetType int32
	ShopType  int32
}

// ShopTypeTable holds ShopType.csv rows in file order.
type ShopTypeTable struct {
	rows []*ShopTypeRow
	byID map[int32]*ShopTypeRow
}

func newShopTypeTable(raw *Table) *ShopTypeTable {
	t := &ShopTypeTable{byID: map[int32]*ShopTypeRow{}}
	for _, r := range raw.Rows {
		row := &ShopTypeRow{
			ShopID:    r.Int32("shopId"),
			ShopName:  r.Str("shopName"),
			ResetType: r.Int32("resetType"),
			ShopType:  r.Int32("shopType"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ShopID] = row
	}
	return t
}

// All returns all shop type configs in file order.
func (t *ShopTypeTable) All() []*ShopTypeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of a shop (Java ShopTypeCache.getOrThrow), or nil.
func (t *ShopTypeTable) Get(shopID int32) *ShopTypeRow {
	if t == nil {
		return nil
	}
	return t.byID[shopID]
}

// ---------- D兑换商店_ExchangeShop ----------

// ExchangeShopRow is one exchange shop product config. Product and Cost use
// the single-object "reward"/"cost" cell ("item#num"); Condition is the single
// "keyv" cell (empty cell -> Keyv{0,0}, like SeparatorDesignParser.parseStruct
// returning a default Keyv).
type ExchangeShopRow struct {
	ID          int32
	ShopID      int32
	Round       int32
	ProductID   int32
	Product     Item
	Condition   Keyv
	LimitType   int32
	Limit       int32
	Cost        Item
	FreeTimes   int32
	Advertising int32
	CloseDay    int32
}

type exchangeShopKey struct {
	shopID    int32
	round     int32
	productID int32
}

type exchangeShopRoundKey struct {
	shopID int32
	round  int32
}

// ExchangeShopTable holds ExchangeShop.csv rows in file order with the
// shopId/round/productId index and shopId/round collector of Java
// ExchangeShopAbstractCache.
type ExchangeShopTable struct {
	rows      []*ExchangeShopRow
	byKey     map[exchangeShopKey]*ExchangeShopRow
	collector map[exchangeShopRoundKey][]*ExchangeShopRow
}

func newExchangeShopTable(raw *Table) *ExchangeShopTable {
	t := &ExchangeShopTable{
		byKey:     map[exchangeShopKey]*ExchangeShopRow{},
		collector: map[exchangeShopRoundKey][]*ExchangeShopRow{},
	}
	for _, r := range raw.Rows {
		row := &ExchangeShopRow{
			ID:          r.Int32("id"),
			ShopID:      r.Int32("shopId"),
			Round:       r.Int32("round"),
			ProductID:   r.Int32("productId"),
			LimitType:   r.Int32("limitType"),
			Limit:       r.Int32("limit"),
			FreeTimes:   r.Int32("freeTimes"),
			Advertising: r.Int32("advertising"),
			CloseDay:    r.Int32("closeDay"),
		}
		if items := r.Items("product"); len(items) > 0 {
			row.Product = items[0]
		}
		if items := r.Items("cost"); len(items) > 0 {
			row.Cost = items[0]
		}
		if kvs := r.Keyvs("condition"); len(kvs) > 0 {
			row.Condition = kvs[0]
		}
		t.rows = append(t.rows, row)
		t.byKey[exchangeShopKey{row.ShopID, row.Round, row.ProductID}] = row
		rk := exchangeShopRoundKey{row.ShopID, row.Round}
		t.collector[rk] = append(t.collector[rk], row)
	}
	return t
}

// All returns all exchange shop configs in file order.
func (t *ExchangeShopTable) All() []*ExchangeShopRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// FindInShopIdRoundProductId mirrors
// ExchangeShopCache.findInShopIdRoundProductIdIndex: returns nil when absent.
func (t *ExchangeShopTable) FindInShopIdRoundProductId(shopID, round, productID int32) *ExchangeShopRow {
	if t == nil {
		return nil
	}
	return t.byKey[exchangeShopKey{shopID, round, productID}]
}

// FindInShopIdRoundCollector mirrors
// ExchangeShopCache.findInShopIdRoundCollector: returns nil when absent.
func (t *ExchangeShopTable) FindInShopIdRoundCollector(shopID, round int32) []*ExchangeShopRow {
	if t == nil {
		return nil
	}
	return t.collector[exchangeShopRoundKey{shopID, round}]
}
