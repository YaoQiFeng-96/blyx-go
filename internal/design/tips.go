package design

// ---------- YLanguageTips_LanguageTips ----------

// LanguageTipsRow is one tips text entry (Java LanguageTipsAbstractCache.
// LanguageTipsCfg). Rows are indexed by langId (string), not by id.
type LanguageTipsRow struct {
	ID     int32
	LangID string
	Cn     string
	En     string
}

// LanguageTipsTable indexes LanguageTips.csv by langId.
type LanguageTipsTable struct {
	byLangID map[string]*LanguageTipsRow
}

func newLanguageTipsTable(raw *Table) *LanguageTipsTable {
	t := &LanguageTipsTable{byLangID: make(map[string]*LanguageTipsRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &LanguageTipsRow{
			ID:     r.Int32("id"),
			LangID: r.Str("langId"),
			Cn:     r.Str("cn"),
			En:     r.Str("en"),
		}
		t.byLangID[row.LangID] = row
	}
	return t
}

// Lookup ports LanguageTipsCache.getText: the cn column for any language
// other than "en", the en column for "en". ok is false when langId is missing.
func (t *LanguageTipsTable) Lookup(language, langID string) (string, bool) {
	if t == nil {
		return "", false
	}
	row := t.byLangID[langID]
	if row == nil {
		return "", false
	}
	if language == "en" {
		return row.En, true
	}
	return row.Cn, true
}

// GetText is Lookup with Java's fallback: a missing langId returns langID.
func (t *LanguageTipsTable) GetText(language, langID string) string {
	if text, ok := t.Lookup(language, langID); ok {
		return text
	}
	return langID
}
