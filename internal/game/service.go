// Package game implements the core game services (player login, logout,
// rename, ...), ported from com.xiugou.x1.game.server.module.player.
package game

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/backstage"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/config"
	"github.com/YaoQiFeng-96/blyx-go/internal/crossclient"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/redisx"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Logout types, from Java LogoutType.
const (
	LogoutAnotherLogin  int32 = 1 // 异地登录
	LogoutIdleTooLong   int32 = 2 // 闲时过长
	LogoutConnectError  int32 = 3 // 连接异常
	LogoutPlayerLogout  int32 = 4 // 玩家登出
	LogoutConnectBreak  int32 = 5 // 连接断开
	LogoutForbid        int32 = 6 // 账号封禁
	LogoutForcedOffline int32 = 7 // 后台强制下线
	LogoutMaintain      int32 = 8 // 服务器维护
)

const dayResetHour = 5 // TimeSetting.oClock default: game day resets at 05:00

// Service is the game logic entry point.
type Service struct {
	cfg        *config.Config
	db         *sql.DB
	logDB      *sql.DB
	tables     *design.Tables
	players    *store.PlayerRepo
	serverInfo *store.ServerInfoRepo
	forbid     *store.ForbidRepo
	reporter   *backstage.Reporter

	playerStatsLogs *store.PlayerStatsLogRepo
	stats           playerStatsState
	serverInfoMu    sync.Mutex

	formations           *store.FormationRepo
	homes                *store.HomeRepo
	openFunctions        *store.OpenFunctionRepo
	mainlinePlayers      *store.MainlinePlayerRepo
	mainlineScenes       *store.MainlineSceneRepo
	heroes               *store.HeroRepo
	heroTroops           *store.HeroTroopRepo
	bags                 *store.BagRepo
	resources            *store.ResourceRepo
	trainingCamp         *store.TrainingCampRepo
	handBooks            *store.HandBookRepo
	evils                *store.EvilRepo
	evilFurnace          *store.EvilFurnaceRepo
	equips               *store.EquipRepo
	equipWears           *store.EquipWearRepo
	equipLogs            *store.EquipLogRepo
	heroLogs             *store.HeroFightingLogRepo
	xslb                 *store.XianShiLiBaoRepo
	xslbPlayers          *store.XianShiLiBaoPlayerRepo
	playerDetails        *store.PlayerDetailRepo
	loginSigns           *store.LoginSignRepo
	privilegeNormals     *store.PrivilegeNormalRepo
	goldenPigs           *store.GoldenPigRepo
	villages             *store.VillageRepo
	villageSystems       *store.VillageSystemRepo
	villageLogs          *store.VillageLogRepo
	purgatories          *store.PurgatoryRepo
	purgatorySystems     *store.PurgatorySystemRepo
	purgatoryLogs        *store.PurgatoryLogRepo
	towers               *store.TowerRepo
	dungeons             *store.DungeonRepo
	promotionControls    *store.PromotionControlRepo
	tongTianTaTeQuan     *store.TongTianTaTeQuanRepo
	chengZhangJiJin      *store.ChengZhangJiJinRepo
	zhiGou               *store.ZhiGouRepo
	zhanLingExp          *store.ZhanLingExpRepo
	zhanLingGoal         *store.ZhanLingGoalRepo
	qiRiMuBiao           *store.QiRiMuBiaoRepo
	chongBang            *store.ChongBangRepo
	huoDongMuBiao        *store.HuoDongMuBiaoRepo
	meiRiChongZhi        *store.MeiRiChongZhiRepo
	privilegeBoosts      *store.PrivilegeBoostRepo
	mailsRepo            *store.MailRepo
	mailPlayers          *store.MailPlayerRepo
	mailSystems          *store.MailSystemRepo
	mailSystemRslts      *store.MailSystemResultRepo
	mailLogs             *store.MailLogRepo
	dailyTasks           *store.DailyTaskRepo
	weeklyTasks          *store.WeeklyTaskRepo
	achievements         *store.AchievementRepo
	chatWorlds           *store.ChatWorldRepo
	shopPlayers          *store.ShopPlayerRepo
	shopSystems          *store.ShopSystemRepo
	shopConds            *store.ShopConditionRepo
	recharges            *store.RechargeRepo
	rechargePlayers      *store.RechargePlayerRepo
	rechargeLogs         *store.PlayerRechargeLogRepo
	firstRecharges       *store.FirstRechargeRepo
	dayRecharges         *store.DayRechargeRepo
	recruits             *store.RecruitRepo
	recruitPointsLogs    *store.RecruitPointsLogRepo
	recruitPrizeDrawLogs *store.RecruitPrizeDrawLogRepo
	recruitRefreshLogs   *store.RecruitRefreshLogRepo
	treasures            *store.TreasureRepo
	rankers              *store.RankerRepo
	rankRewards          *store.RankRewardRepo
	rankPlayers          *store.RankPlayerRepo
	playerFightingLogs   *store.PlayerFightingLogRepo
	arenaPlayers         *store.ArenaPlayerRepo
	arenaRecords         *store.ArenaRecordRepo

	rechargeOrderings map[int32]rechargeOrderingService
	promotionLogics   map[int32]promotionLogicService

	chat        chatState
	sensitive   *sensitiveMatcher
	broadcaster func(proto.Message)
	cross       *crossclient.Client
	rawSender   func(playerID int64, msgID, protoID int32, payload []byte) bool
	redis       *redisx.Client

	events *eventbus.Bus

	onlineCheck  func(int64) bool   // Java PlayerContextManager.isOnline
	onlineLister func() []int64     // Java PlayerContextManager.onlines
	kicker       func(int64, int32) // forced logout (Java PlayerActorPool.tell)
	forbidKicker func(int64, int64) // forbid logout with forbidEndTime ms (Java LogoutInternalMessage.forbidEndTime)

	fightingSystems []heroFightingSystem
	defaultHeroes   map[int32]*pb.PbHero
	storers         map[int32]thingStorer
	outerPush       playerPushFunc

	rankMu       sync.Mutex
	rankTops     map[int32]*rankTopList
	rankRewardMu sync.Mutex

	createMu sync.Mutex
	locks    sync.Map // playerID -> *sync.Mutex

	battleMu     sync.Mutex
	battleCtxs   map[int64]*battleContext // Java MainlineBattleProcessor.playerToContextMap
	goldenPigCtx map[int64]*battleContext // Java GoldenPigBattleProcessor.playerToContextMap
	villageCtx   map[int64]*battleContext // Java VillageDefenseBattleProcessor.playerToContextMap
	purgatoryCtx map[int64]*battleContext // Java PurgatoryBattleProcessor.playerToContextMap
	towerCtx     map[int64]*battleContext // Java BaseTowerBattleProcessor.playerToContextMap (one per tower battle type, shared map here)
	dungeonCtx   map[int64]*battleContext // Java DungeonBattleProcessor.playerToContextMap
	arenaCtx     map[int64]*battleContext // Java ArenaBattleProcessor.playerToContextMap
	currBattle   map[int64]*battleContext // Java BaseBattleProcessor.currBattleContexts

	pushMu  sync.RWMutex
	pushers []pushEntry
}

// NewService wires repositories for the game logic.
func NewService(cfg *config.Config, db *sql.DB, tables *design.Tables) *Service {
	if tables == nil {
		tables = &design.Tables{}
	}
	var reporter *backstage.Reporter
	if cfg.BackstageURL != "" {
		reporter = backstage.NewReporter(cfg.BackstageURL)
	}
	var logDB *sql.DB
	if cfg.LogMySQLDSN != "" {
		if ldb, err := store.Open(cfg.LogMySQLDSN); err == nil {
			logDB = ldb
		} else {
			slog.Warn("open log mysql failed, log tables disabled", "err", err)
		}
	}
	s := &Service{
		cfg:                  cfg,
		db:                   db,
		logDB:                logDB,
		tables:               tables,
		players:              store.NewPlayerRepo(db),
		serverInfo:           store.NewServerInfoRepo(db),
		forbid:               store.NewForbidRepo(db),
		reporter:             reporter,
		playerStatsLogs:      store.NewPlayerStatsLogRepo(logDB),
		stats:                newPlayerStatsState(),
		formations:           store.NewFormationRepo(db),
		homes:                store.NewHomeRepo(db),
		openFunctions:        store.NewOpenFunctionRepo(db),
		mainlinePlayers:      store.NewMainlinePlayerRepo(db),
		mainlineScenes:       store.NewMainlineSceneRepo(db),
		heroes:               store.NewHeroRepo(db),
		heroTroops:           store.NewHeroTroopRepo(db),
		bags:                 store.NewBagRepo(db),
		resources:            store.NewResourceRepo(db),
		trainingCamp:         store.NewTrainingCampRepo(db),
		handBooks:            store.NewHandBookRepo(db),
		evils:                store.NewEvilRepo(db),
		evilFurnace:          store.NewEvilFurnaceRepo(db),
		equips:               store.NewEquipRepo(db),
		equipWears:           store.NewEquipWearRepo(db),
		equipLogs:            store.NewEquipLogRepo(logDB),
		heroLogs:             store.NewHeroFightingLogRepo(logDB),
		xslb:                 store.NewXianShiLiBaoRepo(db),
		xslbPlayers:          store.NewXianShiLiBaoPlayerRepo(db),
		playerDetails:        store.NewPlayerDetailRepo(db),
		loginSigns:           store.NewLoginSignRepo(db),
		privilegeNormals:     store.NewPrivilegeNormalRepo(db),
		goldenPigs:           store.NewGoldenPigRepo(db),
		villages:             store.NewVillageRepo(db),
		villageSystems:       store.NewVillageSystemRepo(db),
		villageLogs:          store.NewVillageLogRepo(logDB),
		purgatories:          store.NewPurgatoryRepo(db),
		purgatorySystems:     store.NewPurgatorySystemRepo(db),
		purgatoryLogs:        store.NewPurgatoryLogRepo(logDB),
		towers:               store.NewTowerRepo(db),
		dungeons:             store.NewDungeonRepo(db),
		promotionControls:    store.NewPromotionControlRepo(db),
		tongTianTaTeQuan:     store.NewTongTianTaTeQuanRepo(db),
		chengZhangJiJin:      store.NewChengZhangJiJinRepo(db),
		zhiGou:               store.NewZhiGouRepo(db),
		zhanLingExp:          store.NewZhanLingExpRepo(db),
		zhanLingGoal:         store.NewZhanLingGoalRepo(db),
		qiRiMuBiao:           store.NewQiRiMuBiaoRepo(db),
		chongBang:            store.NewChongBangRepo(db),
		huoDongMuBiao:        store.NewHuoDongMuBiaoRepo(db),
		meiRiChongZhi:        store.NewMeiRiChongZhiRepo(db),
		privilegeBoosts:      store.NewPrivilegeBoostRepo(db),
		mailsRepo:            store.NewMailRepo(db),
		mailPlayers:          store.NewMailPlayerRepo(db),
		mailSystems:          store.NewMailSystemRepo(db),
		mailSystemRslts:      store.NewMailSystemResultRepo(db),
		mailLogs:             store.NewMailLogRepo(logDB),
		dailyTasks:           store.NewDailyTaskRepo(db),
		weeklyTasks:          store.NewWeeklyTaskRepo(db),
		achievements:         store.NewAchievementRepo(db),
		chatWorlds:           store.NewChatWorldRepo(db),
		shopPlayers:          store.NewShopPlayerRepo(db),
		shopSystems:          store.NewShopSystemRepo(db),
		shopConds:            store.NewShopConditionRepo(db),
		recharges:            store.NewRechargeRepo(db),
		rechargePlayers:      store.NewRechargePlayerRepo(db),
		rechargeLogs:         store.NewPlayerRechargeLogRepo(logDB),
		firstRecharges:       store.NewFirstRechargeRepo(db),
		dayRecharges:         store.NewDayRechargeRepo(db),
		recruits:             store.NewRecruitRepo(db),
		recruitPointsLogs:    store.NewRecruitPointsLogRepo(logDB),
		recruitPrizeDrawLogs: store.NewRecruitPrizeDrawLogRepo(logDB),
		recruitRefreshLogs:   store.NewRecruitRefreshLogRepo(logDB),
		treasures:            store.NewTreasureRepo(db),
		rankers:              store.NewRankerRepo(db),
		rankRewards:          store.NewRankRewardRepo(db),
		rankPlayers:          store.NewRankPlayerRepo(db),
		playerFightingLogs:   store.NewPlayerFightingLogRepo(logDB),
		arenaPlayers:         store.NewArenaPlayerRepo(db),
		arenaRecords:         store.NewArenaRecordRepo(db),
		chat:                 chatState{cds: map[int64]map[int32]int64{}},
		events:               eventbus.New(),
		battleCtxs:           map[int64]*battleContext{},
		goldenPigCtx:         map[int64]*battleContext{},
		villageCtx:           map[int64]*battleContext{},
		purgatoryCtx:         map[int64]*battleContext{},
		towerCtx:             map[int64]*battleContext{},
		dungeonCtx:           map[int64]*battleContext{},
		arenaCtx:             map[int64]*battleContext{},
		currBattle:           map[int64]*battleContext{},
	}
	s.sensitive = loadSensitiveMatcher(tables.CSVPath)
	s.initFightingSystems()
	s.registerStorers()
	s.registerRechargeOrderings()
	s.registerPromotionLogics()
	s.initDefaultHeroes()
	s.registerEvents()
	s.registerModulePushes()
	return s
}

// Tables exposes the loaded design tables.
func (s *Service) Tables() *design.Tables { return s.tables }

// SetOnlineChecker wires the gateway's online-session lookup (Java
// PlayerContextManager.isOnline).
func (s *Service) SetOnlineChecker(fn func(int64) bool) { s.onlineCheck = fn }

// SetOnlineLister wires the gateway's online player list (Java
// PlayerContextManager.onlines) for EVERYONE system mail notifications.
func (s *Service) SetOnlineLister(fn func() []int64) { s.onlineLister = fn }

// SetForbidKicker wires the gateway's forbid logout including forbidEndTime
// (epoch millis, Java LogoutMessage.forbind_end_time).
func (s *Service) SetForbidKicker(fn func(playerID int64, forbidEndTime int64)) { s.forbidKicker = fn }

// isWhite ports PlayerService.isWhite/BackstagePoster.formPost: POST
// /api/isWhiteList to the backstage; only the exact body "true" allows login.
func (s *Service) isWhite(ctx context.Context, channelID int64, openID string) bool {
	form := url.Values{}
	form.Set("channelId", strconv.FormatInt(channelID, 10))
	form.Set("openId", openID)
	body, ok := s.backstageFormPost(ctx, "/api/isWhiteList", form)
	if !ok {
		return false
	}
	return body == "true"
}

func (s *Service) isPlayerOnline(pid int64) bool {
	if s.onlineCheck == nil {
		return false
	}
	return s.onlineCheck(pid)
}

// reportPlayer pushes a player snapshot to the backstage (Java:
// PlayerService.addToReport + reportToBackstage).
func (s *Service) reportPlayer(p *store.Player) {
	if s.reporter == nil || p == nil {
		return
	}
	var born, lastLogin int64
	if !p.InsertTime.IsZero() {
		born = p.InsertTime.UnixMilli()
	}
	if !p.LastLoginTime.IsZero() {
		lastLogin = p.LastLoginTime.UnixMilli()
	}
	s.reporter.ReportPlayer(int32(s.cfg.GameServerID), backstage.PlayerData{
		PlatformID:    int64(s.cfg.PlatformID),
		ChannelID:     int64(p.CreateChannel),
		PlayerID:      p.ID,
		OpenID:        p.OpenID,
		ServerID:      p.ServerID,
		Nick:          p.Nick,
		Head:          p.Head,
		Sex:           p.Sex,
		Level:         p.Level,
		Gold:          p.Gold,
		Diamond:       p.Diamond,
		Online:        p.Online,
		DailyOnline:   int64(p.DailyOnline),
		BornTime:      born,
		LastLoginTime: lastLogin,
		Fighting:      p.Fighting,
	})
}

// Config exposes the loaded configuration.
func (s *Service) Config() *config.Config { return s.cfg }

// SetCrossClient wires the connection to the cross server (nil disables all
// cross RPCs; used by unit tests).
func (s *Service) SetCrossClient(c *crossclient.Client) { s.cross = c }

// SetRawSender wires the gateway session writer used to send async cross
// responses keyed by the original client wrapper message id.
func (s *Service) SetRawSender(fn func(playerID int64, msgID, protoID int32, payload []byte) bool) {
	s.rawSender = fn
}

func (s *Service) sendRawToPlayer(playerID int64, msgID, protoID int32, payload []byte) bool {
	if s.rawSender == nil {
		slog.Debug("raw sender not configured", "playerID", playerID, "protoID", protoID)
		return false
	}
	return s.rawSender(playerID, msgID, protoID, payload)
}

func (s *Service) lockPlayer(id int64) func() {
	v, _ := s.locks.LoadOrStore(id, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// LoginInput is the request data needed by Login.
type LoginInput struct {
	OpenID      string
	ServerID    int32
	DeviceType  string
	DeviceID    string
	ChannelID   int32
	ChannelData []byte
	Reconnect   bool
	RemoteIP    string
}

// LoginResult is the outcome of Login / EasyLogin.
type LoginResult struct {
	Status        pb.LoginStatus
	Player        *store.Player
	IsCreate      bool
	OpenDay       int32
	ForbidEndTime int64
	// Pushes are the PlayerTaskChangeMessage pushes produced by the
	// PlayerCreateEvent/PlayerLoginEvent ITaskEvent changes (Java login()
	// posts the events after addToOnline, before the BASE pushes). The handler
	// queues them right after BindPlayer.
	Pushes []proto.Message
}

// Login ports PlayerHandler.login(PlayerContext, LoginRequest).
func (s *Service) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	if in.ServerID != int32(s.cfg.GameServerID) {
		return nil, bizerr.New(bizerr.ServerNotMatch)
	}
	openID := strings.TrimSpace(in.OpenID)
	if openID == "" {
		return nil, bizerr.New(bizerr.OpenIDNotEmpty)
	}
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return nil, err
	}
	// 正在维护或者服务器还没有对外开放的时候，需要看看是不是白名单账号
	if si.Maintain || !si.Opened {
		if !s.isWhite(ctx, int64(in.ChannelID), in.OpenID) {
			slog.Info("server maintain or not open, reject login", "openID", openID, "maintain", si.Maintain, "opened", si.Opened)
			return &LoginResult{Status: pb.LoginStatus_MAINTAIN}, nil
		}
	}
	forbid, err := s.forbid.IsForbid(ctx, openID)
	if err != nil {
		return nil, err
	}
	if forbid {
		return nil, bizerr.New(bizerr.OpenIDForbid)
	}
	// TODO: 渠道登录校验 difChannelManager.checkLogin(openId, channelData)
	//       当前 channel.identity=other 时 Java 侧为空操作。

	p, err := s.players.GetByOpenIDAndServerID(ctx, openID, in.ServerID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	isCreate := false
	var pushes []proto.Message
	if p == nil {
		np, err := s.createPlayer(ctx, openID, in, now)
		if err != nil {
			return nil, err
		}
		p = np
		isCreate = true
		// Java PlayerHandler.login: post(PlayerCreateEvent)
		// -> TaskChange LOGIN_FIRST_EVERYDAY + LOGIN.
		pushes = s.collectTaskChangeMessages(ctx, p.ID, []taskChange{
			taskChangeOfDefault(TaskLoginFirstEveryday),
			taskChangeOfDefault(TaskLogin),
		})
	} else {
		unlock := s.lockPlayer(p.ID)
		defer unlock()
		// 玩家被封号
		if !p.ForbidEndTime.IsZero() && now.Before(p.ForbidEndTime) {
			return &LoginResult{Status: pb.LoginStatus_FORBID, ForbidEndTime: p.ForbidEndTime.UnixMilli()}, nil
		}
		lastLogin := p.LastLoginTime
		p.Online = true
		p.LastLoginTime = now
		p.LoginIP = in.RemoteIP
		p.LoginDeviceType = in.DeviceType
		p.LoginDeviceID = in.DeviceID
		if err := s.players.Update(ctx, p); err != nil {
			return nil, err
		}
		// Java PlayerHandler.login: post(PlayerLoginEvent.of(player, !sameDay)):
		// first login of the day -> LOGIN_FIRST_EVERYDAY, otherwise LOGIN.
		if sameGameDay(lastLogin, now) {
			pushes = s.collectTaskChangeMessages(ctx, p.ID, []taskChange{taskChangeOfDefault(TaskLogin)})
		} else {
			pushes = s.collectTaskChangeMessages(ctx, p.ID, []taskChange{taskChangeOfDefault(TaskLoginFirstEveryday)})
		}
	}
	s.onPlayerLoginStats(ctx, p, isCreate)
	s.reportPlayer(p)
	return &LoginResult{
		Status:   pb.LoginStatus_NORMAL,
		Player:   p,
		IsCreate: isCreate,
		OpenDay:  s.openedDay(si, now),
		Pushes:   pushes,
	}, nil
}

// EasyLogin ports PlayerHandler.easyLogin: login only if the player already exists.
func (s *Service) EasyLogin(ctx context.Context, serverID int32, openID, deviceType, remoteIP string) (*LoginResult, error) {
	if serverID != int32(s.cfg.GameServerID) {
		return nil, bizerr.New(bizerr.ServerNotMatch)
	}
	openID = strings.TrimSpace(openID)
	if openID == "" {
		return nil, bizerr.New(bizerr.OpenIDNotEmpty)
	}
	p, err := s.players.GetByOpenIDAndServerID(ctx, openID, serverID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, openID)
	}
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return nil, err
	}
	unlock := s.lockPlayer(p.ID)
	defer unlock()
	now := time.Now()
	lastLogin := p.LastLoginTime
	p.Online = true
	p.LastLoginTime = now
	p.LoginIP = remoteIP
	p.LoginDeviceType = deviceType
	p.LoginDeviceID = ""
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	// Java easyLogin -> PlayerLoginMessage(isCreate=false) -> PlayerLoginEvent.
	var pushes []proto.Message
	if sameGameDay(lastLogin, now) {
		pushes = s.collectTaskChangeMessages(ctx, p.ID, []taskChange{taskChangeOfDefault(TaskLogin)})
	} else {
		pushes = s.collectTaskChangeMessages(ctx, p.ID, []taskChange{taskChangeOfDefault(TaskLoginFirstEveryday)})
	}
	s.onPlayerLoginStats(ctx, p, false)
	s.reportPlayer(p)
	return &LoginResult{
		Status:   pb.LoginStatus_NORMAL,
		Player:   p,
		IsCreate: false,
		OpenDay:  s.openedDay(si, now),
		Pushes:   pushes,
	}, nil
}

func (s *Service) createPlayer(ctx context.Context, openID string, in LoginInput, now time.Time) (*store.Player, error) {
	s.createMu.Lock()
	defer s.createMu.Unlock()

	if existing, err := s.players.GetByOpenIDAndServerID(ctx, openID, in.ServerID); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}

	nick, err := s.generateNick(ctx)
	if err != nil {
		return nil, err
	}
	base := (int64(s.cfg.PlatformID)*10000 + int64(s.cfg.GameServerID)) << 25
	const maxRetry = 5
	for i := 0; i < maxRetry; i++ {
		nextID, err := s.players.NextID(ctx, base)
		if err != nil {
			return nil, err
		}
		p := &store.Player{
			ID:               nextID,
			OpenID:           openID,
			ServerID:         in.ServerID,
			Nick:             nick,
			Head:             "",
			Level:            1,
			Sex:              0,
			Online:           true,
			LastLoginTime:    now,
			LastLogoutTime:   now,
			ForbidEndTime:    now,
			DailyTime:        now,
			LoginIP:          in.RemoteIP,
			LoginDeviceType:  in.DeviceType,
			LoginDeviceID:    in.DeviceID,
			CreateIP:         in.RemoteIP,
			CreateDeviceType: in.DeviceType,
			CreateDeviceID:   in.DeviceID,
			CreateChannel:    in.ChannelID,
			InsertTime:       now,
			UpdateTime:       now,
		}
		err = s.players.Insert(ctx, p)
		if err == nil {
			slog.Info("player created", "id", p.ID, "openID", openID, "nick", nick)
			s.addFreshPlayer(p)
			// Java: PlayerCreateEvent listeners (hero reward, first formation,
			// first mainline scene). Hero/thing initialization arrives with the
			// bag module; mainline scene is created here.
			if err := s.onPlayerCreate(ctx, p.ID); err != nil {
				slog.Error("player create init failed", "id", p.ID, "err", err)
			}
			return p, nil
		}
		if store.IsDuplicateKey(err) {
			// id 或 open_id+server_id 冲突：重查 openId，若仍不存在则重新取 id
			if existing, e2 := s.players.GetByOpenIDAndServerID(ctx, openID, in.ServerID); e2 == nil && existing != nil {
				return existing, nil
			}
			continue
		}
		return nil, err
	}
	return nil, fmt.Errorf("create player failed: id conflict retries exhausted")
}

func (s *Service) generateNick(ctx context.Context) (string, error) {
	for i := 0; i < 10; i++ {
		nick := s.randomNick()
		exists, err := s.players.NickExists(ctx, nick)
		if err != nil {
			return "", err
		}
		if !exists {
			return nick, nil
		}
		nick = nick + fmt.Sprintf("%05d", rand.IntN(90000)+10000)
		exists, err = s.players.NickExists(ctx, nick)
		if err != nil {
			return "", err
		}
		if !exists {
			return nick, nil
		}
	}
	return "", bizerr.New(bizerr.RequestFailed)
}

var fallbackFirst = []string{"天", "云", "风", "雨", "月", "星", "雪", "霜", "山", "河", "青", "墨", "清", "明", "若", "子", "无", "轻", "飞", "流"}
var fallbackSecond = []string{"之", "然", "轩", "宇", "辰", "泽", "霖", "逸", "尘", "歌", "雪", "月", "风", "霜", "影", "痕", "语", "心", "意", "行", "岚", "溪", "川"}

func (s *Service) randomNick() string {
	sex := 1
	if rand.IntN(2) == 1 {
		sex = 2
	}
	if s.tables != nil && s.tables.NameRandom != nil {
		if n, err := s.tables.NameRandom.Generate(s.cfg.Language, sex); err == nil && n != "" {
			return n
		}
	}
	return fallbackFirst[rand.IntN(len(fallbackFirst))] + fallbackSecond[rand.IntN(len(fallbackSecond))]
}

// Logout updates the player row when a session ends (ports PlayerHandler.logout(LogoutInternalMessage)).
func (s *Service) Logout(ctx context.Context, playerID int64, logoutType int32) {
	if playerID <= 0 {
		return
	}
	unlock := s.lockPlayer(playerID)
	defer unlock()
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		slog.Error("logout: load player failed", "playerID", playerID, "err", err)
		return
	}
	if p == nil {
		return
	}
	now := time.Now()
	if logoutType != LogoutAnotherLogin {
		p.Online = false
	}
	p.LastLogoutTime = now
	if !p.LastLoginTime.IsZero() {
		if sec := int32(now.Sub(p.LastLoginTime) / time.Second); sec > 0 {
			p.DailyOnline += sec
		}
	}
	if err := s.players.Update(ctx, p); err != nil {
		slog.Error("logout: update player failed", "playerID", playerID, "err", err)
	}
	if logoutType != LogoutAnotherLogin {
		s.statsRemoveOnline(playerID)
	}
	s.reportPlayer(p)
	// PlayerLogoutEvent listeners ported so far: MainlinePlayerService.listen and
	// BaseBattleProcessor.listen (cleanOnLogout for GOLDEN_PIG / VILLAGE_DEFENSE / PURGATORY).
	s.onMainlineLogout(ctx, playerID)
	s.onGoldenPigLogout(playerID)
	s.onVillageLogout(playerID)
	s.onPurgatoryLogout(playerID)
	s.onTowerLogout(playerID)
	s.onDungeonLogout(playerID)
	s.onArenaLogout(playerID)
}

// ChangeName ports PlayerHandler.changeName (first rename is free, later renames are TODO).
func (s *Service) ChangeName(ctx context.Context, playerID int64, newName string) (*store.Player, error) {
	if newName == "" {
		return nil, bizerr.New(bizerr.StringEmpty)
	}
	if playerID <= 0 {
		return nil, bizerr.New(bizerr.PlayerNotReady)
	}
	unlock := s.lockPlayer(playerID)
	defer unlock()
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(playerID))
	}
	// Java: playerService.hasNick(newName) -> REPEATED_NICK（nickCache 含自己当前昵称）
	exists, err := s.players.NickExists(ctx, newName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, bizerr.New(bizerr.RepeatedNick)
	}
	// TODO: 敏感词校验（SensitiveUtil.hasSensitive + 渠道 difChannelManager.checkName）
	if p.ChangeNameNum > 0 {
		// 非首次改名消耗（Java: thingService.cost(player_renick_cost, PLAYER_CHANGE_NAME)）
		if _, err := s.ThingCost(ctx, playerID, s.tables.BattleConst.Items("player_renick_cost"), NoticeSilent); err != nil {
			return nil, err
		}
	}
	p.Nick = newName
	p.ChangeNameNum++
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	s.reportPlayer(p)
	return p, nil
}

func (s *Service) mainServerInfo(ctx context.Context) (*store.ServerInfo, error) {
	si, err := s.serverInfo.Get(ctx, int32(s.cfg.GameServerID))
	if err != nil {
		return nil, err
	}
	if si != nil {
		return si, nil
	}
	// Java ServerInfoService.getMain(): 行不存在时按 game.open.type 创建
	now := time.Now()
	si = &store.ServerInfo{ID: int32(s.cfg.GameServerID)}
	if s.cfg.OpenType == 1 {
		si.OpenTime = now
		si.Opened = true
	} else {
		si.OpenTime = time.Date(2099, 12, 31, 23, 59, 0, 0, now.Location())
	}
	if err := s.serverInfo.Insert(ctx, si); err != nil {
		return nil, err
	}
	return si, nil
}

// nextDayOTime ports TimeSetting.nextDayOTime: the next game-day reset
// (05:00). Before 05:00 it returns today's 05:00, otherwise tomorrow's 05:00.
func nextDayOTime(now time.Time) time.Time {
	y, m, d := now.Date()
	five := time.Date(y, m, d, dayResetHour, 0, 0, 0, now.Location())
	if !now.Before(five) {
		five = five.AddDate(0, 0, 1)
	}
	return five
}

// openedDay ports ServerInfoService.getOpenedDay + TimeSetting.daysFromTimeToNow.
func (s *Service) openedDay(si *store.ServerInfo, now time.Time) int32 {
	if si.OpenTime.IsZero() {
		return 0
	}
	loc := now.Location()
	y, m, d := si.OpenTime.In(loc).Date()
	zero := time.Date(y, m, d, 0, 0, 0, 0, loc)
	five := zero.Add(time.Duration(dayResetHour) * time.Hour)
	if si.OpenTime.Before(five) {
		// 5点前开的服，到5点之后就算第二天
		five = five.Add(-24 * time.Hour)
	}
	if !now.After(five) {
		return 0
	}
	return int32(now.Sub(five)/(24*time.Hour)) + 1
}
