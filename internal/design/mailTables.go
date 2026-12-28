package design

// ---------- Y邮件表_Mail ----------

// MailRow is one mail template (Java MailAbstractCache.MailCfg). The
// ServerTitleFormat/ServerContentFormat columns are arg conversion rules
// ("SHOW" / "PLAYER" / "ITEM") and ExpireDay is the mail expiry in days.
type MailRow struct {
	ID                  int32
	Comment             string
	ExpireDay           int32
	ServerTitleFormat   []string
	ServerContentFormat []string
	Title               string
	Content             string
}

// MailTable indexes Mail.csv by template id.
type MailTable struct {
	rows []*MailRow
	byID map[int32]*MailRow
}

func newMailTable(raw *Table) *MailTable {
	t := &MailTable{byID: make(map[int32]*MailRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &MailRow{
			ID:                  r.Int32("id"),
			Comment:             r.Str("comment"),
			ExpireDay:           r.Int32("ExpirDay"),
			ServerTitleFormat:   r.Strs("serverTitleFormat"),
			ServerContentFormat: r.Strs("serverContentFormat"),
			Title:               r.Str("title"),
			Content:             r.Str("content"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *MailTable) All() []*MailRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the template of id or nil (Java MailCache.getOrThrow callers
// turn nil into DesignNotFound).
func (t *MailTable) Get(id int32) *MailRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
