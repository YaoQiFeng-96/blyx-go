package backstage

import (
	"context"
	"database/sql"
	"time"
)

// apiDocEntry mirrors one @ApiDocument + @RequestMapping endpoint that Java
// ApiDocService.start() would insert/update in the api_doc table.
type apiDocEntry struct {
	HrefURL    string
	Comment    string
	ParamForm  string
	ReturnForm string
}

// SyncAPIDocs ports ApiDocService.start(): for every documented controller
// endpoint, insert a missing api_doc row or update comment/param_form/
// return_form when the stored value differs. Existing rows not in the seed
// (e.g. manually maintained public endpoints) are left untouched, matching
// Java (it never deletes rows).
func (s *Server) SyncAPIDocs(ctx context.Context) error {
	db := s.store.db
	rows, err := db.QueryContext(ctx, "SELECT id, href_url, comment, param_form, return_form FROM api_doc")
	if err != nil {
		return err
	}
	type existingDoc struct {
		id      int64
		comment sql.NullString
		param   sql.NullString
		ret     sql.NullString
	}
	docMap := make(map[string]*existingDoc)
	for rows.Next() {
		var href sql.NullString
		d := &existingDoc{}
		if err := rows.Scan(&d.id, &href, &d.comment, &d.param, &d.ret); err != nil {
			rows.Close()
			return err
		}
		if href.Valid {
			docMap[href.String] = d
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	now := time.Now().Truncate(time.Second)
	for _, e := range apiDocSeed {
		doc, ok := docMap[e.HrefURL]
		if !ok {
			if _, err := db.ExecContext(ctx,
				"INSERT INTO api_doc (insert_time, update_time, href_url, comment, param_form, return_form) VALUES (?,?,?,?,?,?)",
				now, now, e.HrefURL, e.Comment, e.ParamForm, e.ReturnForm); err != nil {
				return err
			}
			continue
		}
		changed := false
		if !doc.comment.Valid || doc.comment.String != e.Comment {
			doc.comment = sql.NullString{String: e.Comment, Valid: true}
			changed = true
		}
		if !doc.param.Valid || doc.param.String != e.ParamForm {
			doc.param = sql.NullString{String: e.ParamForm, Valid: true}
			changed = true
		}
		if !doc.ret.Valid || doc.ret.String != e.ReturnForm {
			doc.ret = sql.NullString{String: e.ReturnForm, Valid: true}
			changed = true
		}
		if changed {
			if _, err := db.ExecContext(ctx,
				"UPDATE api_doc SET update_time=?, href_url=?, comment=?, param_form=?, return_form=? WHERE id=?",
				now, e.HrefURL, doc.comment.String, doc.param.String, doc.ret.String, doc.id); err != nil {
				return err
			}
		}
	}
	return nil
}
