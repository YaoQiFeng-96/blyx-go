// Package gameapi hosts the HTTP APIs exposed by the Java game server's
// embedded Tomcat (server.port, default 20004): recharge callback / virtual
// recharge / recharge product config update. Later M5 endpoints (/mailApi/*,
// GM APIs) can be registered on the same server.
package gameapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/game"
)

// serverResponse mirrors pojo.xiugou.x1.pojo.module.server.ServerResponse
// (Gson omits a null data field).
type serverResponse struct {
	Code    int32  `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data,omitempty"`
}

type rechargeProductCfgForm struct {
	ID    int32  `json:"id"`
	Name  string `json:"name"`
	Desc  string `json:"desc"`
	Money int64  `json:"money"`
}

type giftCodeCfgForm struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type itemCfgForm struct {
	ID      int32  `json:"id"`
	Name    string `json:"name"`
	Kind    int32  `json:"kind,omitempty"`
	Quality int32  `json:"quality,omitempty"`
}

type gameCauseForm struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

// Server is the game HTTP API server.
type Server struct {
	svc        *game.Service
	mux        *http.ServeMux
	httpSrv    *http.Server
	listenAddr string

	fixCodeFolder   string
	fixDesignFolder string
}

// New creates the game HTTP API server.
func New(svc *game.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.mux.HandleFunc("/rechargeApi/rechargeCallback", s.handleRechargeCallback)
	s.mux.HandleFunc("/rechargeApi/virtualRecharge", s.handleVirtualRecharge)
	s.mux.HandleFunc("/rechargeProductCfgApi/update", s.handleRechargeProductCfgUpdate)
	s.mux.HandleFunc("/giftCodeApi/update", s.handleGiftCodeCfgUpdate)
	s.mux.HandleFunc("/itemCfgApi/update", s.handleItemCfgUpdate)
	s.mux.HandleFunc("/gameCauseApi/update", s.handleGameCauseUpdate)
	s.mux.HandleFunc("/serverApi/openNow", s.handleServerOpenNow)
	s.mux.HandleFunc("/serverApi/setOpenTime", s.handleServerSetOpenTime)
	s.mux.HandleFunc("/serverApi/maintain", s.handleServerMaintain)
	s.mux.HandleFunc("/serverApi/testRunning", s.handleServerTestRunning)
	s.mux.HandleFunc("/mailApi/sendMailSystem", s.handleMailSendSystem)
	s.mux.HandleFunc("/mailApi/deleteMailSystem", s.handleMailDeleteSystem)
	s.mux.HandleFunc("/mailApi/queryPlayerMails", s.handleMailQueryPlayerMails)
	s.mux.HandleFunc("/mailApi/deletePlayerMail", s.handleMailDeletePlayerMail)
	s.mux.HandleFunc("/playerApi/info", s.handlePlayerInfo)
	s.mux.HandleFunc("/playerApi/heroes", s.handlePlayerHeroes)
	s.mux.HandleFunc("/playerApi/bag", s.handlePlayerBag)
	s.mux.HandleFunc("/playerApi/onlines", s.handlePlayerOnlines)
	s.mux.HandleFunc("/playerApi/forbid", s.handlePlayerForbid)
	s.mux.HandleFunc("/playerApi/forbidList", s.handlePlayerForbidList)
	s.mux.HandleFunc("/playerApi/forcedOffline", s.handlePlayerForcedOffline)
	s.mux.HandleFunc("/playerApi/forceChangeName", s.handlePlayerForceChangeName)
	s.mux.HandleFunc("/godFingerApi/sendGift", s.handleGodFingerSendGift)
	s.mux.HandleFunc("/gmApi/sendItem", s.handleGMSendItem)
	s.mux.HandleFunc("/serverApi/runCommand", s.handleServerRunCommand)
	s.mux.HandleFunc("/fixCodeApi/upload", s.handleFixCodeApiUpload)
	s.mux.HandleFunc("/fixDesignApi/upload", s.handleFixDesignApiUpload)
	s.mux.HandleFunc("/fixCodeApi/patch", s.handleFixCodeApiPatch)
	return s
}

// Handler exposes the mux (useful in tests).
func (s *Server) Handler() http.Handler { return s.mux }

// Start listens and serves HTTP on port.
func (s *Server) Start(port int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	s.listenAddr = ln.Addr().String()
	s.httpSrv = &http.Server{Handler: s.mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := s.httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			slog.Error("game api http server stopped", "err", err)
		}
	}()
	return nil
}

// Addr returns the listen address.
func (s *Server) Addr() string { return s.listenAddr }

// Shutdown stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpSrv == nil {
		return nil
	}
	return s.httpSrv.Shutdown(ctx)
}

func writeResponse(w http.ResponseWriter, res serverResponse) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	_ = json.NewEncoder(w).Encode(res)
}

func failResponse(w http.ResponseWriter, err error) {
	writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
}

// GET/POST /rechargeApi/rechargeCallback?orderId=&payMoney=&test=&backstageOrderId=
func (s *Server) handleRechargeCallback(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		failResponse(w, err)
		return
	}
	orderID := r.FormValue("orderId")
	payMoneyStr := r.FormValue("payMoney")
	testStr := r.FormValue("test")
	backstageOrderID := r.FormValue("backstageOrderId")
	if orderID == "" || payMoneyStr == "" || testStr == "" || backstageOrderID == "" {
		writeResponse(w, serverResponse{Code: 1, Message: "缺少参数"})
		return
	}
	payMoney, err := strconv.ParseInt(payMoneyStr, 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "payMoney参数错误"})
		return
	}
	test, err := strconv.ParseBool(testStr)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "test参数错误"})
		return
	}
	slog.Info("收到充值回调", "orderID", orderID, "payMoney", payMoney, "test", test, "backstageOrderID", backstageOrderID)
	code, err := s.svc.RechargeCallback(r.Context(), orderID, payMoney, test, backstageOrderID)
	if err != nil {
		slog.Error(fmt.Sprintf("充值订单%s处理异常", orderID), "err", err)
		failResponse(w, err)
		return
	}
	if code == game.RechargeCallbackRepeat {
		slog.Error("充值订单已发货", "orderID", orderID)
		writeResponse(w, serverResponse{Code: 1900001, Message: "订单重复"})
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// GET/POST /rechargeApi/virtualRecharge?playerId=&productId=
func (s *Server) handleVirtualRecharge(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		failResponse(w, err)
		return
	}
	playerID, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	productID, err := strconv.Atoi(r.FormValue("productId"))
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "productId参数错误"})
		return
	}
	if err := s.svc.VirtualRecharge(r.Context(), playerID, int32(productID)); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// GET/POST /rechargeProductCfgApi/update
func writeServerCode(w http.ResponseWriter, code int32, err error) {
	if err != nil {
		slog.Error("server api failed", "err", err)
		writeResponse(w, serverResponse{Code: game.ServerCodeFail, Message: err.Error()})
		return
	}
	switch code {
	case game.ServerCodeSuccess:
		writeResponse(w, serverResponse{Code: code, Message: "SUCCESS"})
	case game.ServerCodeServerOpened:
		writeResponse(w, serverResponse{Code: code, Message: "服务器已开，无法修改开服时间"})
	default:
		writeResponse(w, serverResponse{Code: code, Message: "FAIL"})
	}
}

// POST/GET /serverApi/openNow
func (s *Server) handleServerOpenNow(w http.ResponseWriter, r *http.Request) {
	code, err := s.svc.ServerOpenNow(r.Context())
	writeServerCode(w, code, err)
}

// POST/GET /serverApi/setOpenTime?openTime=
func (s *Server) handleServerSetOpenTime(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	openTimeMs, err := strconv.ParseInt(r.FormValue("openTime"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: game.ServerCodeFail, Message: "openTime参数错误"})
		return
	}
	code, serr := s.svc.ServerSetOpenTime(r.Context(), time.UnixMilli(openTimeMs))
	writeServerCode(w, code, serr)
}

// POST/GET /serverApi/maintain?maintain=
func (s *Server) handleServerMaintain(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	maintain, err := strconv.ParseBool(r.FormValue("maintain"))
	if err != nil {
		writeResponse(w, serverResponse{Code: game.ServerCodeFail, Message: "maintain参数错误"})
		return
	}
	code, serr := s.svc.ServerSetMaintain(r.Context(), maintain)
	writeServerCode(w, code, serr)
}

// POST/GET /serverApi/testRunning
func (s *Server) handleServerTestRunning(w http.ResponseWriter, r *http.Request) {
	writeResponse(w, serverResponse{Code: game.ServerCodeSuccess, Message: "SUCCESS"})
}

// POST /mailApi/sendMailSystem (JSON body MailToGameServer)
func (s *Server) handleMailSendSystem(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	var in game.MailToGameServer
	if err := json.Unmarshal(body, &in); err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	slog.Info("收到系统邮件添加请求", "mailId", in.ID)
	code, msg := s.svc.SendMailSystem(r.Context(), in)
	if code != 0 && code != game.MailSystemRepeatCode {
		slog.Warn("系统邮件添加失败", "mailId", in.ID, "message", msg)
	}
	writeResponse(w, serverResponse{Code: code, Message: msg})
}

// GET/POST /mailApi/deleteMailSystem?mailSystemId=
func (s *Server) handleMailDeleteSystem(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	id, err := strconv.ParseInt(r.FormValue("mailSystemId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "mailSystemId参数错误"})
		return
	}
	if err := s.svc.DeleteMailSystem(r.Context(), id); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// GET/POST /mailApi/queryPlayerMails?playerId=
func (s *Server) handleMailQueryPlayerMails(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	playerID, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	data, err := s.svc.QueryPlayerMails(r.Context(), playerID)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS", Data: data})
}

// GET/POST /mailApi/deletePlayerMail?playerId=&mailId=
func (s *Server) handleMailDeletePlayerMail(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	playerID, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	mailID, err := strconv.ParseInt(r.FormValue("mailId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "mailId参数错误"})
		return
	}
	if err := s.svc.DeletePlayerMail(r.Context(), playerID, mailID); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

func writePlayerNotFound(w http.ResponseWriter) {
	writeResponse(w, serverResponse{Code: game.ServerCodePlayerNotFound, Message: "未找到玩家"})
}

func writeJSONData(w http.ResponseWriter, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS", Data: string(b)})
}

// GET/POST /playerApi/info?playerId=
func (s *Server) handlePlayerInfo(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	pid, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	form, found, err := s.svc.PlayerDetail(r.Context(), pid)
	if err != nil {
		failResponse(w, err)
		return
	}
	if !found {
		writePlayerNotFound(w)
		return
	}
	writeJSONData(w, form)
}

// GET/POST /playerApi/heroes?playerId=
func (s *Server) handlePlayerHeroes(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	pid, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	list, found, err := s.svc.PlayerHeroes(r.Context(), pid)
	if err != nil {
		failResponse(w, err)
		return
	}
	if !found {
		writePlayerNotFound(w)
		return
	}
	if list == nil {
		list = make([]game.HeroForm, 0)
	}
	writeJSONData(w, list)
}

// GET/POST /playerApi/bag?playerId=
func (s *Server) handlePlayerBag(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	pid, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	list, err := s.svc.PlayerBag(r.Context(), pid)
	if err != nil {
		failResponse(w, err)
		return
	}
	if list == nil {
		list = make([]game.BagForm, 0)
	}
	writeJSONData(w, list)
}

// GET/POST /playerApi/onlines
func (s *Server) handlePlayerOnlines(w http.ResponseWriter, r *http.Request) {
	table, err := s.svc.PlayerOnlines(r.Context())
	if err != nil {
		failResponse(w, err)
		return
	}
	writeJSONData(w, table)
}

// GET/POST /playerApi/forbid?playerId=&forbidEndTime=
func (s *Server) handlePlayerForbid(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	pid, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	forbidEndTime, err := strconv.ParseInt(r.FormValue("forbidEndTime"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "forbidEndTime参数错误"})
		return
	}
	found, err := s.svc.PlayerForbid(r.Context(), pid, forbidEndTime)
	if err != nil {
		failResponse(w, err)
		return
	}
	if !found {
		writePlayerNotFound(w)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// POST /playerApi/forbidList (JSON body ForbidTable)
func (s *Server) handlePlayerForbidList(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	var in game.ForbidTable
	if err := json.Unmarshal(body, &in); err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	if err := s.svc.PlayerForbidList(r.Context(), in.OpenIDs); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// GET/POST /playerApi/forcedOffline?playerId=
func (s *Server) handlePlayerForcedOffline(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	pid, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	s.svc.PlayerForcedOffline(r.Context(), pid)
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// GET/POST /playerApi/forceChangeName?playerId=
func (s *Server) handlePlayerForceChangeName(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	pid, err := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: "playerId参数错误"})
		return
	}
	if err := s.svc.PlayerForceChangeName(r.Context(), pid); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// POST /godFingerApi/sendGift (JSON body GodFingerTable)
func (s *Server) handleGodFingerSendGift(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	var in game.GodFingerTable
	if err := json.Unmarshal(body, &in); err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	if err := s.svc.GodFingerSendGift(r.Context(), in.Datas); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// POST /gmApi/sendItem (JSON body GMSendItemsRequest)
func (s *Server) handleGMSendItem(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	var in game.GMSendItemsRequest
	if err := json.Unmarshal(body, &in); err != nil {
		writeResponse(w, serverResponse{Code: 1, Message: err.Error()})
		return
	}
	if err := s.svc.GMSendItems(r.Context(), in); err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

func (s *Server) handleRechargeProductCfgUpdate(w http.ResponseWriter, r *http.Request) {
	tbl := s.svc.Tables().RechargeProduct
	list := make([]rechargeProductCfgForm, 0)
	if tbl != nil {
		for _, row := range tbl.All() {
			list = append(list, rechargeProductCfgForm{
				ID:    row.ID,
				Name:  row.Name,
				Desc:  row.Describe,
				Money: row.Money,
			})
		}
	}
	data, err := json.Marshal(list)
	if err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS", Data: string(data)})
}

func (s *Server) handleGiftCodeCfgUpdate(w http.ResponseWriter, r *http.Request) {
	tbl := s.svc.Tables().GiftCode
	list := make([]giftCodeCfgForm, 0)
	if tbl != nil {
		for _, row := range tbl.All() {
			list = append(list, giftCodeCfgForm{ID: row.ID, Name: row.Name})
		}
	}
	data, err := json.Marshal(list)
	if err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS", Data: string(data)})
}

func (s *Server) handleItemCfgUpdate(w http.ResponseWriter, r *http.Request) {
	tbl := s.svc.Tables().Item
	list := make([]itemCfgForm, 0)
	if tbl != nil {
		for _, row := range tbl.All() {
			list = append(list, itemCfgForm{ID: row.ID, Name: row.Name, Kind: row.Kind, Quality: row.Quality})
		}
	}
	data, err := json.Marshal(list)
	if err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS", Data: string(data)})
}

func (s *Server) handleGameCauseUpdate(w http.ResponseWriter, r *http.Request) {
	rows := game.GameCauseAll()
	list := make([]gameCauseForm, 0, len(rows))
	for _, row := range rows {
		list = append(list, gameCauseForm{ID: row.ID, Name: row.Name})
	}
	data, err := json.Marshal(list)
	if err != nil {
		failResponse(w, err)
		return
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS", Data: string(data)})
}
