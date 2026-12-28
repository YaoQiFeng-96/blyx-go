package backstage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// msPtr converts a DB time into the epoch-millisecond representation used by
// the Java Jackson LocalDateTime serializer (nil stays null).
func msPtr(t time.Time) *int64 {
	if t.IsZero() {
		return nil
	}
	v := t.UnixMilli()
	return &v
}

func scanBool(s string) bool { return parseBoolStr(s) }

// ---- user ----

type dbUser struct {
	InsertTime       time.Time
	UpdateTime       time.Time
	ID               int64
	Name             string
	Password         string
	Level            int
	SuperUser        bool
	UpUserID         int64
	Phone            string
	MailAddress      string
	Usable           bool
	CanReadSensitive bool
}

type userJSON struct {
	InsertTime       *int64 `json:"insertTime"`
	UpdateTime       *int64 `json:"updateTime"`
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Password         string `json:"password"`
	Level            int    `json:"level"`
	SuperUser        bool   `json:"superUser"`
	UpUserID         int64  `json:"upUserId"`
	Phone            string `json:"phone"`
	MailAddress      string `json:"mailAddress"`
	Usable           bool   `json:"usable"`
	CanReadSensitive bool   `json:"canReadSensitive"`
}

func (u *dbUser) toJSON(maskPassword bool) userJSON {
	pwd := u.Password
	if maskPassword {
		pwd = "******"
	}
	return userJSON{
		InsertTime:       msPtr(u.InsertTime),
		UpdateTime:       msPtr(u.UpdateTime),
		ID:               u.ID,
		Name:             u.Name,
		Password:         pwd,
		Level:            u.Level,
		SuperUser:        u.SuperUser,
		UpUserID:         u.UpUserID,
		Phone:            u.Phone,
		MailAddress:      u.MailAddress,
		Usable:           u.Usable,
		CanReadSensitive: u.CanReadSensitive,
	}
}

// toVOMaskedJSON mirrors the VO built in UserController.userJson: fresh User
// object with null insertTime/updateTime and masked password.
func (u *dbUser) toVOMaskedJSON() userJSON {
	return userJSON{
		ID:               u.ID,
		Name:             u.Name,
		Password:         "******",
		Level:            u.Level,
		SuperUser:        u.SuperUser,
		UpUserID:         u.UpUserID,
		Phone:            u.Phone,
		MailAddress:      u.MailAddress,
		Usable:           u.Usable,
		CanReadSensitive: u.CanReadSensitive,
	}
}

const userColumns = `insert_time, update_time, id, name, password, level, super_user, up_user_id, phone, mail_address, usable, can_read_sensitive`

func scanUser(sc interface{ Scan(dest ...any) error }) (*dbUser, error) {
	u := &dbUser{}
	var insertTime, updateTime sql.NullTime
	var superUser, usable, canReadSensitive string
	err := sc.Scan(&insertTime, &updateTime, &u.ID, &u.Name, &u.Password, &u.Level, &superUser, &u.UpUserID, &u.Phone, &u.MailAddress, &usable, &canReadSensitive)
	if err != nil {
		return nil, err
	}
	u.InsertTime = timeVal(insertTime)
	u.UpdateTime = timeVal(updateTime)
	u.SuperUser = scanBool(superUser)
	u.Usable = scanBool(usable)
	u.CanReadSensitive = scanBool(canReadSensitive)
	return u, nil
}

func (s *Store) getUserByName(ctx context.Context, name string) (*dbUser, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM user WHERE name = ? LIMIT 1", name))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (s *Store) getUserByID(ctx context.Context, id int64) (*dbUser, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM user WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (s *Store) queryUsers(ctx context.Context, level, page, pageSize int) (int64, []*dbUser, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	var count int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM user WHERE level >= ?", level).Scan(&count); err != nil {
		return 0, nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+userColumns+" FROM user WHERE level >= ? ORDER BY id LIMIT ?, ?",
		level, (page-1)*pageSize, pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbUser, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, u)
	}
	return count, out, rows.Err()
}

func (s *Store) insertUser(ctx context.Context, u *dbUser) error {
	now := time.Now().Truncate(time.Second)
	u.InsertTime, u.UpdateTime = now, now
	res, err := s.db.ExecContext(ctx, `INSERT INTO user (insert_time, update_time, name, password, level, super_user, up_user_id, phone, mail_address, usable, can_read_sensitive)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		now, now, u.Name, u.Password, u.Level, boolStr(u.SuperUser), u.UpUserID, u.Phone, u.MailAddress, boolStr(u.Usable), boolStr(u.CanReadSensitive))
	if err != nil {
		return err
	}
	u.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) updateUser(ctx context.Context, u *dbUser) error {
	now := time.Now().Truncate(time.Second)
	u.UpdateTime = now
	_, err := s.db.ExecContext(ctx, `UPDATE user SET update_time=?, name=?, password=?, super_user=?, phone=?, mail_address=?, usable=?, can_read_sensitive=? WHERE id=?`,
		now, u.Name, u.Password, boolStr(u.SuperUser), u.Phone, u.MailAddress, boolStr(u.Usable), boolStr(u.CanReadSensitive), u.ID)
	return err
}

func (s *Store) deleteUser(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM user WHERE id = ?", id)
	return err
}

// ---- menus ----

type dbSystemMenu struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	Title      string
	Sort       int64
	Icon       string
	RouteName  string
	RoutePath  string
	Component  string
}

type systemMenuJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Sort       int64  `json:"sort"`
	Icon       string `json:"icon"`
	RouteName  string `json:"routeName"`
	RoutePath  string `json:"routePath"`
	Component  string `json:"component"`
}

func (m *dbSystemMenu) toJSON() systemMenuJSON {
	return systemMenuJSON{msPtr(m.InsertTime), msPtr(m.UpdateTime), m.ID, m.Title, m.Sort, m.Icon, m.RouteName, m.RoutePath, m.Component}
}

type dbModuleMenu struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	SystemID   int64
	Title      string
	Sort       int64
	Icon       string
	RouteName  string
	RoutePath  string
	Component  string
}

type moduleMenuJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	SystemID   int64  `json:"systemId"`
	Title      string `json:"title"`
	Sort       int64  `json:"sort"`
	Icon       string `json:"icon"`
	RouteName  string `json:"routeName"`
	RoutePath  string `json:"routePath"`
	Component  string `json:"component"`
}

func (m *dbModuleMenu) toJSON() moduleMenuJSON {
	return moduleMenuJSON{msPtr(m.InsertTime), msPtr(m.UpdateTime), m.ID, m.SystemID, m.Title, m.Sort, m.Icon, m.RouteName, m.RoutePath, m.Component}
}

type dbFunctionMenu struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	ModuleID   int64
	Title      string
	Sort       int64
	Icon       string
	RouteName  string
	RoutePath  string
	AuthClazz  string
}

type functionMenuJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	ModuleID   int64  `json:"moduleId"`
	Title      string `json:"title"`
	Sort       int64  `json:"sort"`
	Icon       string `json:"icon"`
	RouteName  string `json:"routeName"`
	RoutePath  string `json:"routePath"`
	AuthClazz  string `json:"authClazz"`
}

func (m *dbFunctionMenu) toJSON() functionMenuJSON {
	return functionMenuJSON{msPtr(m.InsertTime), msPtr(m.UpdateTime), m.ID, m.ModuleID, m.Title, m.Sort, m.Icon, m.RouteName, m.RoutePath, m.AuthClazz}
}

const systemMenuCols = `insert_time, update_time, id, title, sort, icon, route_name, route_path, component`
const moduleMenuCols = `insert_time, update_time, id, system_id, title, sort, icon, route_name, route_path, component`
const functionMenuCols = `insert_time, update_time, id, module_id, title, sort, icon, route_name, route_path, auth_clazz`

func scanSystemMenu(sc interface{ Scan(dest ...any) error }) (*dbSystemMenu, error) {
	m := &dbSystemMenu{}
	var it, ut sql.NullTime
	err := sc.Scan(&it, &ut, &m.ID, &m.Title, &m.Sort, &m.Icon, &m.RouteName, &m.RoutePath, &m.Component)
	if err != nil {
		return nil, err
	}
	m.InsertTime, m.UpdateTime = timeVal(it), timeVal(ut)
	return m, nil
}

func scanModuleMenu(sc interface{ Scan(dest ...any) error }) (*dbModuleMenu, error) {
	m := &dbModuleMenu{}
	var it, ut sql.NullTime
	err := sc.Scan(&it, &ut, &m.ID, &m.SystemID, &m.Title, &m.Sort, &m.Icon, &m.RouteName, &m.RoutePath, &m.Component)
	if err != nil {
		return nil, err
	}
	m.InsertTime, m.UpdateTime = timeVal(it), timeVal(ut)
	return m, nil
}

func scanFunctionMenu(sc interface{ Scan(dest ...any) error }) (*dbFunctionMenu, error) {
	m := &dbFunctionMenu{}
	var it, ut sql.NullTime
	err := sc.Scan(&it, &ut, &m.ID, &m.ModuleID, &m.Title, &m.Sort, &m.Icon, &m.RouteName, &m.RoutePath, &m.AuthClazz)
	if err != nil {
		return nil, err
	}
	m.InsertTime, m.UpdateTime = timeVal(it), timeVal(ut)
	return m, nil
}

func listSystemMenus(ctx context.Context, db *sql.DB) ([]*dbSystemMenu, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+systemMenuCols+" FROM menu1_system ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbSystemMenu, 0)
	for rows.Next() {
		m, err := scanSystemMenu(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func getSystemMenu(ctx context.Context, db *sql.DB, id int64) (*dbSystemMenu, error) {
	m, err := scanSystemMenu(db.QueryRowContext(ctx, "SELECT "+systemMenuCols+" FROM menu1_system WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

func listModuleMenus(ctx context.Context, db *sql.DB) ([]*dbModuleMenu, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+moduleMenuCols+" FROM menu2_module ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbModuleMenu, 0)
	for rows.Next() {
		m, err := scanModuleMenu(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func getModuleMenu(ctx context.Context, db *sql.DB, id int64) (*dbModuleMenu, error) {
	m, err := scanModuleMenu(db.QueryRowContext(ctx, "SELECT "+moduleMenuCols+" FROM menu2_module WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

func listFunctionMenus(ctx context.Context, db *sql.DB) ([]*dbFunctionMenu, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+functionMenuCols+" FROM menu3_function ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbFunctionMenu, 0)
	for rows.Next() {
		m, err := scanFunctionMenu(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func getFunctionMenu(ctx context.Context, db *sql.DB, id int64) (*dbFunctionMenu, error) {
	m, err := scanFunctionMenu(db.QueryRowContext(ctx, "SELECT "+functionMenuCols+" FROM menu3_function WHERE id = ? LIMIT 1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

// ---- user_function ----

type dbUserFunction struct {
	InsertTime    time.Time
	UpdateTime    time.Time
	ID            int64
	UserID        int64
	UserName      string
	FunctionID    int64
	FunctionName  string
	Writee        bool
	GrantUserID   int64
	GrantUserName string
}

type userFunctionJSON struct {
	InsertTime    *int64 `json:"insertTime"`
	UpdateTime    *int64 `json:"updateTime"`
	ID            int64  `json:"id"`
	UserID        int64  `json:"userId"`
	UserName      string `json:"userName"`
	FunctionID    int64  `json:"functionId"`
	FunctionName  string `json:"functionName"`
	Writee        bool   `json:"writee"`
	GrantUserID   int64  `json:"grantUserId"`
	GrantUserName string `json:"grantUserName"`
}

func (f *dbUserFunction) toJSON() userFunctionJSON {
	return userFunctionJSON{msPtr(f.InsertTime), msPtr(f.UpdateTime), f.ID, f.UserID, f.UserName, f.FunctionID, f.FunctionName, f.Writee, f.GrantUserID, f.GrantUserName}
}

const userFunctionCols = `insert_time, update_time, id, user_id, user_name, function_id, function_name, writee, grant_user_id, grant_user_name`

func scanUserFunction(sc interface{ Scan(dest ...any) error }) (*dbUserFunction, error) {
	f := &dbUserFunction{}
	var it, ut sql.NullTime
	var writee string
	err := sc.Scan(&it, &ut, &f.ID, &f.UserID, &f.UserName, &f.FunctionID, &f.FunctionName, &writee, &f.GrantUserID, &f.GrantUserName)
	if err != nil {
		return nil, err
	}
	f.InsertTime, f.UpdateTime = timeVal(it), timeVal(ut)
	f.Writee = scanBool(writee)
	return f, nil
}

func (s *Store) listUserFunctions(ctx context.Context, userID int64) ([]*dbUserFunction, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+userFunctionCols+" FROM user_function WHERE user_id = ? ORDER BY id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbUserFunction, 0)
	for rows.Next() {
		f, err := scanUserFunction(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) queryUserFunctions(ctx context.Context, userName string, page, limit int) (int64, []*dbUserFunction, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 200
	}
	where := ""
	args := []any{}
	if userName != "" {
		where = " WHERE user_name LIKE ?"
		args = append(args, "%"+userName+"%")
	}
	var count int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM user_function"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*limit, limit)
	rows, err := s.db.QueryContext(ctx, "SELECT "+userFunctionCols+" FROM user_function"+where+" ORDER BY id LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]*dbUserFunction, 0)
	for rows.Next() {
		f, err := scanUserFunction(rows)
		if err != nil {
			return 0, nil, err
		}
		out = append(out, f)
	}
	return count, out, rows.Err()
}

func (s *Store) insertUserFunction(ctx context.Context, f *dbUserFunction) error {
	now := time.Now().Truncate(time.Second)
	f.InsertTime, f.UpdateTime = now, now
	res, err := s.db.ExecContext(ctx, `INSERT INTO user_function (insert_time, update_time, user_id, user_name, function_id, function_name, writee, grant_user_id, grant_user_name)
		VALUES (?,?,?,?,?,?,?,?,?)`, now, now, f.UserID, f.UserName, f.FunctionID, f.FunctionName, boolStr(f.Writee), f.GrantUserID, f.GrantUserName)
	if err != nil {
		return err
	}
	f.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) updateUserFunctionWritee(ctx context.Context, f *dbUserFunction) error {
	now := time.Now().Truncate(time.Second)
	f.UpdateTime = now
	_, err := s.db.ExecContext(ctx, "UPDATE user_function SET writee=?, update_time=? WHERE id=?", boolStr(f.Writee), now, f.ID)
	return err
}

func (s *Store) deleteUserFunctionsByIDs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	q := "DELETE FROM user_function WHERE id IN ("
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		if i > 0 {
			q += ","
		}
		q += "?"
		args = append(args, id)
	}
	q += ")"
	_, err := s.db.ExecContext(ctx, q, args...)
	return err
}

func (s *Store) deleteUserFunctionsByUser(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM user_function WHERE user_id = ?", userID)
	return err
}

// ---- api_doc ----

type dbApiDoc struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	HrefURL    string
	Comment    string
	ParamForm  string
	ReturnForm string
}

type apiDocJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	HrefURL    string `json:"hrefUrl"`
	Comment    string `json:"comment"`
	ParamForm  string `json:"paramForm"`
	ReturnForm string `json:"returnForm"`
}

func (d *dbApiDoc) toJSON() apiDocJSON {
	return apiDocJSON{msPtr(d.InsertTime), msPtr(d.UpdateTime), d.ID, d.HrefURL, d.Comment, d.ParamForm, d.ReturnForm}
}

func listApiDocs(ctx context.Context, db *sql.DB) ([]*dbApiDoc, error) {
	rows, err := db.QueryContext(ctx, "SELECT insert_time, update_time, id, COALESCE(href_url,''), COALESCE(comment,''), COALESCE(param_form,''), COALESCE(return_form,'') FROM api_doc ORDER BY href_url")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*dbApiDoc, 0)
	for rows.Next() {
		d := &dbApiDoc{}
		var it, ut sql.NullTime
		if err := rows.Scan(&it, &ut, &d.ID, &d.HrefURL, &d.Comment, &d.ParamForm, &d.ReturnForm); err != nil {
			return nil, err
		}
		d.InsertTime, d.UpdateTime = timeVal(it), timeVal(ut)
		out = append(out, d)
	}
	return out, rows.Err()
}

// ---- user_log_YYYYMM (x1_backlog) ----

func userLogTable(ts time.Time) string {
	return "user_log_" + ts.Format("200601")
}

func ensureUserLogTable(ctx context.Context, db *sql.DB, table string) error {
	q := fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s` ("+
		"`insert_time` datetime DEFAULT NULL, `update_time` datetime DEFAULT NULL,"+
		"`id` bigint NOT NULL AUTO_INCREMENT, `user_id` bigint DEFAULT '0', `user_name` varchar(255) DEFAULT '',"+
		"`request_url` varchar(255) DEFAULT '', `param` text, `time` datetime DEFAULT NULL,"+
		"PRIMARY KEY (`id`), KEY `user_id` (`user_id`) USING BTREE) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4", table)
	_, err := db.ExecContext(ctx, q)
	return err
}

type dbUserLog struct {
	InsertTime time.Time
	UpdateTime time.Time
	ID         int64
	UserID     int64
	UserName   string
	RequestURL string
	Param      string
	Time       time.Time
}

type userLogJSON struct {
	InsertTime *int64 `json:"insertTime"`
	UpdateTime *int64 `json:"updateTime"`
	ID         int64  `json:"id"`
	UserID     int64  `json:"userId"`
	UserName   string `json:"userName"`
	RequestURL string `json:"requestUrl"`
	Param      string `json:"param"`
	Time       *int64 `json:"time"`
}

func (l *dbUserLog) toJSON() userLogJSON {
	return userLogJSON{msPtr(l.InsertTime), msPtr(l.UpdateTime), l.ID, l.UserID, l.UserName, l.RequestURL, l.Param, msPtr(l.Time)}
}

func (s *Server) insertUserLog(ctx context.Context, sess *adminSession, requestURL, param string) {
	if s.backlog == nil {
		return
	}
	now := time.Now().Truncate(time.Second)
	table := userLogTable(now)
	if err := ensureUserLogTable(ctx, s.backlog, table); err != nil {
		return
	}
	_, _ = s.backlog.ExecContext(ctx, fmt.Sprintf("INSERT INTO `%s` (insert_time, update_time, user_id, user_name, request_url, param, time) VALUES (?,?,?,?,?,?,?)", table),
		now, now, sess.UserID, sess.Name, requestURL, param, now)
}

func (s *Server) queryUserLogs(ctx context.Context, table, userName string, startUnix, endUnix int64, page, limit int) (int64, []userLogJSON, error) {
	if s.backlog == nil {
		return 0, []userLogJSON{}, nil
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	if err := ensureUserLogTable(ctx, s.backlog, table); err != nil {
		return 0, nil, err
	}
	where := ""
	args := []any{}
	if userName != "" {
		where = " WHERE user_name LIKE ?"
		args = append(args, "%"+userName+"%")
	}
	addCond := func(cond string, v any) {
		if where == "" {
			where = " WHERE " + cond
		} else {
			where += " AND " + cond
		}
		args = append(args, v)
	}
	if startUnix > 0 {
		addCond("`time` >= ?", time.Unix(startUnix, 0).Format("2006-01-02 15:04:05"))
	}
	if endUnix > 0 {
		addCond("`time` <= ?", time.Unix(endUnix, 0).Format("2006-01-02 15:04:05"))
	}
	var count int64
	if err := s.backlog.QueryRowContext(ctx, "SELECT COUNT(*) FROM `"+table+"`"+where, args...).Scan(&count); err != nil {
		return 0, nil, err
	}
	qargs := append(append([]any{}, args...), (page-1)*limit, limit)
	rows, err := s.backlog.QueryContext(ctx, "SELECT insert_time, update_time, id, user_id, user_name, request_url, param, time FROM `"+table+"`"+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := make([]userLogJSON, 0)
	for rows.Next() {
		l := &dbUserLog{}
		var it, ut, tm sql.NullTime
		var param sql.NullString
		if err := rows.Scan(&it, &ut, &l.ID, &l.UserID, &l.UserName, &l.RequestURL, &param, &tm); err != nil {
			return 0, nil, err
		}
		l.InsertTime, l.UpdateTime, l.Time = timeVal(it), timeVal(ut), timeVal(tm)
		l.Param = param.String
		out = append(out, l.toJSON())
	}
	return count, out, rows.Err()
}
