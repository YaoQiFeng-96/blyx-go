package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
	"github.com/YaoQiFeng-96/blyx-go/internal/xjson"
)

// ---------- ArenaPlayerService ----------

// createArenaPlayerRow ports PlayerOneToOneService.newWhenPlayerCreate for
// ArenaPlayerService: insert the createWhenNull row at player create without
// the daily reset (ArenaPlayerService.createWhenNull sets dailyTime=now,
// competitors=[], score=0).
func (s *Service) createArenaPlayerRow(ctx context.Context, pid int64) error {
	cur, err := s.arenaPlayers.Get(ctx, pid)
	if err != nil {
		return err
	}
	if cur != nil {
		return nil
	}
	now := time.Now()
	row := &store.ArenaPlayer{
		Pid:             pid,
		DailyTime:       now,
		CompetitorsJSON: "[]",
		Score:           0,
	}
	if err := s.arenaPlayers.Insert(ctx, row); err != nil && !store.IsDuplicateKey(err) {
		return err
	}
	return nil
}

// getArenaPlayerEntity ports PlayerOneToOneResetableService.getEntity: create
// when null, then advance daily_time and clear the daily counters when now is
// after daily_time (a freshly inserted row always triggers the reset).
func (s *Service) getArenaPlayerEntity(ctx context.Context, pid int64) (*store.ArenaPlayer, error) {
	row, err := s.arenaPlayers.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row == nil {
		now := time.Now()
		row = &store.ArenaPlayer{
			Pid:             pid,
			DailyTime:       now,
			CompetitorsJSON: "[]",
			Score:           0,
		}
		if err := s.arenaPlayers.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.arenaPlayers.Get(ctx, pid)
			if err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("arena_player row missing after duplicate insert")
			}
		}
	}
	now := time.Now()
	if row.DailyTime.IsZero() || now.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(now)
		row.ChallengeNum = 0
		row.BuyNum = 0
		if err := s.arenaPlayers.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

func decodeArenaCompetitors(raw string) []xjson.ArenaCompetitor {
	if strings.TrimSpace(raw) == "" {
		return []xjson.ArenaCompetitor{}
	}
	var out []xjson.ArenaCompetitor
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []xjson.ArenaCompetitor{}
	}
	if out == nil {
		out = []xjson.ArenaCompetitor{}
	}
	return out
}

func pbRankerToCompetitor(pbRanker *pb.PbArenaRanker) xjson.ArenaCompetitor {
	return xjson.ArenaCompetitor{
		ID:         pbRanker.GetPlayerId(),
		ServerZone: pbRanker.GetServerId(),
		Nick:       pbRanker.GetNick(),
		Score:      pbRanker.GetScore(),
		Fighting:   pbRanker.GetFighting(),
		Head:       pbRanker.GetHead(),
		Image:      pbRanker.GetImage(),
		Rank:       pbRanker.GetRank(),
	}
}

func competitorToPbRanker(c xjson.ArenaCompetitor) *pb.PbArenaRanker {
	return &pb.PbArenaRanker{
		Rank:     c.Rank,
		PlayerId: c.ID,
		Nick:     c.Nick,
		Score:    c.Score,
		Fighting: c.Fighting,
		Head:     c.Head,
		ServerId: c.ServerZone,
		Image:    c.Image,
	}
}

func (s *Service) arenaPlayerServerID(ctx context.Context, pid int64) (int32, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return 0, err
	}
	if p == nil {
		return 0, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	return p.ServerID, nil
}

// ---------- TemplateFighter helpers ----------

func heroXJSONPanelAttr(hero *store.Hero) xjson.BattleAttr {
	return battleAttrToXJSON(battleAttrFromJSON(hero.PanelAttrJSON))
}

func battleAttrToXJSON(a *pb.PbBattleAttr) xjson.BattleAttr {
	var out xjson.BattleAttr
	raw := battleAttrToJSON(a)
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func xjsonBattleAttrToPB(a xjson.BattleAttr) *pb.PbBattleAttr {
	raw, err := json.Marshal(a)
	if err != nil {
		return &pb.PbBattleAttr{}
	}
	return battleAttrFromJSON(string(raw))
}

func sortedHeroPositions(posMap map[int32]heroPos, byPos bool) []heroPos {
	out := make([]heroPos, 0, len(posMap))
	for _, p := range posMap {
		out = append(out, p)
	}
	if byPos {
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Pos != out[j].Pos {
				return out[i].Pos < out[j].Pos
			}
			return out[i].Identity < out[j].Identity
		})
	} else {
		sort.SliceStable(out, func(i, j int) bool { return out[i].Identity < out[j].Identity })
	}
	return out
}

// buildFormationFighter ports FormationService.buildFighter.
func (s *Service) buildFormationFighter(ctx context.Context, pid int64, formation *store.Formation) (*xjson.TemplateFighter, error) {
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	fighter := &xjson.TemplateFighter{
		ID:       player.ID,
		ServerID: player.ServerID,
		Nick:     player.Nick,
		Level:    player.Level,
		Type:     1,
		Fighting: formation.Fighting,
		Sprites:  make([]xjson.TemplateSprite, 0),
	}
	posMap := parseFormationPositions(formation.PositionsJSON)
	for _, hp := range sortedHeroPositions(posMap, true) {
		hero, err := s.heroes.GetByPidAndIdentity(ctx, pid, hp.Identity)
		if err != nil {
			return nil, err
		}
		if hero == nil {
			return nil, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(hp.Identity))
		}
		fighter.Sprites = append(fighter.Sprites, xjson.TemplateSprite{
			Identity:  hero.Identity,
			Level:     hero.Level,
			PanelAttr: heroXJSONPanelAttr(hero),
			Pos:       hp.Pos,
		})
	}
	return fighter, nil
}

// buildArenaDefenderFighter ports ArenaHandler @PlayerToOtherRequestCmd
// challenge: uses ARENA_DEF formation (falling back to ARENA when empty) and
// intentionally does not set TemplateSprite.pos (Java bug).
func (s *Service) buildArenaDefenderFighter(ctx context.Context, pid int64) (*xjson.TemplateFighter, error) {
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	fighter := &xjson.TemplateFighter{
		ID:       player.ID,
		ServerID: player.ServerID,
		Nick:     player.Nick,
		Level:    player.Level,
		Type:     1,
		Fighting: player.Fighting,
		Sprites:  make([]xjson.TemplateSprite, 0),
	}
	formation, err := s.getFormationEntity(ctx, pid, BattleTypeArenaDef)
	if err != nil {
		return nil, err
	}
	posMap := parseFormationPositions(formation.PositionsJSON)
	if len(posMap) == 0 {
		formation, err = s.getFormationEntity(ctx, pid, BattleTypeArena)
		if err != nil {
			return nil, err
		}
		posMap = parseFormationPositions(formation.PositionsJSON)
	}
	for _, hp := range sortedHeroPositions(posMap, false) {
		hero, err := s.heroes.GetByPidAndIdentity(ctx, pid, hp.Identity)
		if err != nil {
			return nil, err
		}
		if hero == nil {
			return nil, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(hp.Identity))
		}
		fighter.Sprites = append(fighter.Sprites, xjson.TemplateSprite{
			Identity:  hero.Identity,
			Level:     hero.Level,
			PanelAttr: heroXJSONPanelAttr(hero),
		})
	}
	return fighter, nil
}

func buildPbArenaFighter(fighter *xjson.TemplateFighter, score int64) *pb.PbArenaFighter {
	out := &pb.PbArenaFighter{
		Nick:     fighter.Nick,
		Score:    score,
		Fighting: fighter.Fighting,
	}
	for _, sp := range fighter.Sprites {
		out.HeroPoss = append(out.HeroPoss, &pb.PbArenaHero{Identity: sp.Identity, Pos: sp.Pos})
	}
	return out
}

// ---------- ArenaHandler (game) ----------

// ArenaTopInfo ports ArenaHandler.topInfo (@PlayerCmd): forwards the request
// to the cross server; the response arrives asynchronously as PlayerCross.
func (s *Service) ArenaTopInfo(ctx context.Context, pid int64, msgID int32, req *pb.ArenaTopInfoRequest) error {
	if s.cross == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	s.cross.WritePlayer(pid, msgID, int32(pb.ArenaTopInfoRequest_ID), req)
	return nil
}

// ArenaResumeInfo ports ArenaHandler.resumeInfo (@PlayerCmd).
func (s *Service) ArenaResumeInfo(ctx context.Context, pid int64, msgID int32) error {
	if s.cross == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	serverID, err := s.arenaPlayerServerID(ctx, pid)
	if err != nil {
		return err
	}
	s.cross.WritePlayer(pid, msgID, int32(pb.ArenaResumeInfoRpcRequest_ID), &pb.ArenaResumeInfoRpcRequest{ServerId: serverID})
	return nil
}

// ArenaInfo ports ArenaHandler.info (@PlayerCmd).
func (s *Service) ArenaInfo(ctx context.Context, pid int64, msgID int32) error {
	if s.cross == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	serverID, err := s.arenaPlayerServerID(ctx, pid)
	if err != nil {
		return err
	}
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, pid)
	if err != nil {
		return err
	}
	competitors := decodeArenaCompetitors(arenaPlayer.CompetitorsJSON)
	req := &pb.ArenaInfoRpcRequest{
		ServerId: serverID,
		Refresh:  time.Now().UnixMilli() > arenaPlayer.AutoRefreshTime || len(competitors) == 0,
	}
	s.cross.WritePlayer(pid, msgID, int32(pb.ArenaInfoRpcRequest_ID), req)
	return nil
}

// handleArenaResumeInfoResponse ports @PlayerCrossCmd resumeInfo.
func (s *Service) handleArenaResumeInfoResponse(ctx context.Context, pid int64, rpc *pb.ArenaResumeInfoRpcResponse) (proto.Message, error) {
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if arenaPlayer.Score != rpc.GetScore() {
		arenaPlayer.Score = rpc.GetScore()
		if err := s.arenaPlayers.Update(ctx, arenaPlayer); err != nil {
			return nil, err
		}
	}
	return &pb.ArenaResumeInfoResponse{
		Rank:       rpc.GetRank(),
		Score:      rpc.GetScore(),
		SettleTime: rpc.GetSettleTime(),
	}, nil
}

// handleArenaInfoResponse ports @PlayerCrossCmd info.
func (s *Service) handleArenaInfoResponse(ctx context.Context, pid int64, rpc *pb.ArenaInfoRpcResponse) (proto.Message, error) {
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	builder := &pb.ArenaInfoResponse{
		TopPlayers:   rpc.GetTopPlayers(),
		MyRank:       rpc.GetMyRank(),
		Competitors:  rpc.GetCompetitors(),
		BuyNum:       arenaPlayer.BuyNum,
		ChallengeNum: arenaPlayer.ChallengeNum,
		RefreshTime:  arenaPlayer.HandRefreshTime,
	}
	if len(rpc.GetCompetitors()) > 0 {
		comps := make([]xjson.ArenaCompetitor, 0, len(rpc.GetCompetitors()))
		for _, item := range rpc.GetCompetitors() {
			comps = append(comps, pbRankerToCompetitor(item))
		}
		arenaPlayer.CompetitorsJSON = xjson.MarshalCompetitors(comps)
		arenaPlayer.AutoRefreshTime = time.Now().UnixMilli() + 30*60*1000
		if err := s.arenaPlayers.Update(ctx, arenaPlayer); err != nil {
			return nil, err
		}
	} else {
		for _, c := range decodeArenaCompetitors(arenaPlayer.CompetitorsJSON) {
			builder.Competitors = append(builder.Competitors, competitorToPbRanker(c))
		}
	}
	return builder, nil
}

// ArenaChallenge ports ArenaHandler.challenge (@PlayerCmd).
func (s *Service) ArenaChallenge(ctx context.Context, pid int64, msgID int32, req *pb.ArenaChallengeRequest) error {
	if s.cross == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	serverID, err := s.arenaPlayerServerID(ctx, pid)
	if err != nil {
		return err
	}
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, pid)
	if err != nil {
		return err
	}
	var target *xjson.ArenaCompetitor
	comps := decodeArenaCompetitors(arenaPlayer.CompetitorsJSON)
	for i := range comps {
		if comps[i].ID == req.GetPlayerId() && comps[i].ServerZone == req.GetServerId() {
			t := comps[i]
			target = &t
			break
		}
	}
	if target == nil {
		return bizerr.New(bizerr.ArenaCompetitorMiss)
	}
	result, resultMain, err := s.buildFormationResult(ctx, pid, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return err
	}
	if _, err := s.saveFormationResult(ctx, pid, BattleTypeArena, resultMain, result); err != nil {
		return err
	}
	if target.ServerZone <= 0 {
		s.cross.WritePlayer(pid, msgID, int32(pb.ArenaChallengeRobotRpcRequest_ID), &pb.ArenaChallengeRobotRpcRequest{
			PlayerId: req.GetPlayerId(),
			ServerId: 0,
		})
		return nil
	}
	s.cross.JumpRequest(pid, serverID, target.ID, target.ServerZone, msgID,
		int32(pb.ArenaChallengeFighterRpcRequest_ID), &pb.ArenaChallengeFighterRpcRequest{
			PlayerId: target.ID,
			ServerId: target.ServerZone,
		})
	return nil
}

// arenaChallengeResponse builds the ArenaChallengeResponse for both the robot
// and player defender paths.
func (s *Service) arenaChallengeResponse(ctx context.Context, pid int64, fighterJSON string) (*pb.ArenaChallengeResponse, error) {
	defender := &xjson.TemplateFighter{}
	if err := json.Unmarshal([]byte(fighterJSON), defender); err != nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	if defender.Sprites == nil {
		defender.Sprites = []xjson.TemplateSprite{}
	}
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	normalized, err := json.Marshal(defender)
	if err != nil {
		return nil, err
	}
	arenaPlayer.TemplateFighterJSON = string(normalized)
	if err := s.arenaPlayers.Update(ctx, arenaPlayer); err != nil {
		return nil, err
	}
	var target *xjson.ArenaCompetitor
	comps := decodeArenaCompetitors(arenaPlayer.CompetitorsJSON)
	for i := range comps {
		if comps[i].ID == defender.ID && comps[i].ServerZone == defender.ServerID {
			t := comps[i]
			target = &t
			break
		}
	}
	var targetScore int64
	if target != nil {
		targetScore = target.Score
	}
	formation, err := s.getFormationEntity(ctx, pid, BattleTypeArena)
	if err != nil {
		return nil, err
	}
	if len(parseFormationPositions(formation.PositionsJSON)) == 0 {
		formation, err = s.getFormationEntity(ctx, pid, BattleTypeMainline)
		if err != nil {
			return nil, err
		}
	}
	attacker, err := s.buildFormationFighter(ctx, pid, formation)
	if err != nil {
		return nil, err
	}
	return &pb.ArenaChallengeResponse{
		Attacker: buildPbArenaFighter(attacker, arenaPlayer.Score),
		Defender: buildPbArenaFighter(defender, targetScore),
	}, nil
}

// handleArenaChallengeRobotResponse ports @PlayerCrossCmd challenge.
func (s *Service) handleArenaChallengeRobotResponse(ctx context.Context, pid int64, rpc *pb.ArenaChallengeRobotRpcResponse) (proto.Message, error) {
	return s.arenaChallengeResponse(ctx, pid, rpc.GetFighterJson())
}

// arenaHandleToOtherChallengeRequest ports @PlayerToOtherRequestCmd challenge
// (runs on the target player's server).
func (s *Service) arenaHandleToOtherChallengeRequest(ctx context.Context, targetPID int64) (*pb.ArenaChallengeFighterRpcResponse, error) {
	unlock := s.lockPlayer(targetPID)
	defer unlock()
	defender, err := s.buildArenaDefenderFighter(ctx, targetPID)
	if err != nil {
		return nil, err
	}
	player, err := s.players.GetByID(ctx, targetPID)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(targetPID))
	}
	raw, err := json.Marshal(defender)
	if err != nil {
		return nil, err
	}
	return &pb.ArenaChallengeFighterRpcResponse{
		PlayerId:    player.ID,
		ServerId:    player.ServerID,
		FighterJson: string(raw),
	}, nil
}

// handleArenaChallengeFighterResponse ports @PlayerToOtherResponseCmd
// challenge (runs on the origin/attacker's server).
func (s *Service) handleArenaChallengeFighterResponse(ctx context.Context, originPID int64, rpc *pb.ArenaChallengeFighterRpcResponse) (proto.Message, error) {
	return s.arenaChallengeResponse(ctx, originPID, rpc.GetFighterJson())
}

// ArenaRefresh ports ArenaHandler.refresh (@PlayerCmd; the cooldown check is
// commented out in Java).
func (s *Service) ArenaRefresh(ctx context.Context, pid int64, msgID int32) error {
	if s.cross == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	serverID, err := s.arenaPlayerServerID(ctx, pid)
	if err != nil {
		return err
	}
	s.cross.WritePlayer(pid, msgID, int32(pb.ArenaRefreshRpcRequest_ID), &pb.ArenaRefreshRpcRequest{ServerId: serverID})
	return nil
}

// handleArenaRefreshResponse ports @PlayerCrossCmd refresh.
func (s *Service) handleArenaRefreshResponse(ctx context.Context, pid int64, rpc *pb.ArenaRefreshRpcResponse) (proto.Message, error) {
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	comps := make([]xjson.ArenaCompetitor, 0, len(rpc.GetCompetitors()))
	for _, item := range rpc.GetCompetitors() {
		comps = append(comps, pbRankerToCompetitor(item))
	}
	arenaPlayer.CompetitorsJSON = xjson.MarshalCompetitors(comps)
	arenaPlayer.HandRefreshTime = time.Now().UnixMilli() + 10*60*1000
	if err := s.arenaPlayers.Update(ctx, arenaPlayer); err != nil {
		return nil, err
	}
	return &pb.ArenaRefreshResponse{Competitors: rpc.GetCompetitors()}, nil
}

// ArenaRecord ports ArenaHandler.record (@PlayerCmd).
func (s *Service) ArenaRecord(ctx context.Context, pid int64) (*pb.ArenaRecordResponse, error) {
	rows, err := s.arenaRecords.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	resp := &pb.ArenaRecordResponse{}
	for _, row := range rows {
		resp.Records = append(resp.Records, &pb.PbArenaRecord{
			PlayerId:   row.OtherPid,
			Nick:       row.OtherNick,
			Head:       row.Head,
			BattleTime: row.BattleTime,
			Result:     row.Result,
			Score:      row.Score,
		})
	}
	return resp, nil
}

// ---------- settlement mails (top-level @CrossCmd) ----------

// newArenaSettleMail builds the settlement mail. The deployment Mail CSV lacks
// the two Arena templates (3800001/3800002) even though Java's MailTemplate
// enum defines them; Java newMail would throw DesignNotFound. We fall back to
// an argument-less 10-day mail so rewards still reach players.
func (s *Service) newArenaSettleMail(ctx context.Context, receiver int64, template int32, rewards []design.Item, cause int32) (*store.Mail, error) {
	m, err := s.newMail(ctx, receiver, template, nil, nil, rewards, cause)
	if err == nil {
		return m, nil
	}
	var be *bizerr.Error
	if errors.As(err, &be) && be.Code == bizerr.DesignNotFound {
		slog.Warn("arena settle mail template missing, using fallback", "template", template)
		return &store.Mail{
			Receiver:        receiver,
			Template:        template,
			TitleArgsJSON:   "[]",
			ContentArgsJSON: "[]",
			Attachment:      encodeMailAttachment(rewards),
			GameCause:       cause,
			GameCauseText:   gameCauseText(cause),
			ExpireTime:      time.Now().AddDate(0, 0, 10),
		}, nil
	}
	return nil, err
}

func (s *Service) arenaDailySettle(msg *pb.ArenaDailySettleRpcMessage) {
	ctx := context.Background()
	slog.Info("收到竞技场每日结算奖励消息", "count", len(msg.GetRankers()))
	var mails []*store.Mail
	for _, ranker := range msg.GetRankers() {
		cfg := s.tables.ArenaDailyReward.GetReward(ranker.GetRank())
		if cfg == nil {
			slog.Error("arena daily reward config missing", "rank", ranker.GetRank())
			continue
		}
		m, err := s.newArenaSettleMail(ctx, ranker.GetPlayerId(), MailTemplateArenaDaily, cfg.Rewards, GameCauseArenaDailyReward)
		if err != nil {
			slog.Error("arena daily settle newMail failed", "player", ranker.GetPlayerId(), "err", err)
			continue
		}
		mails = append(mails, m)
	}
	if err := s.sendMails(ctx, mails, NoticeNormal); err != nil {
		slog.Error("arena daily settle sendMails failed", "err", err)
	}
}

func (s *Service) arenaSeasonSettle(msg *pb.ArenaSeasonSettleRpcMessage) {
	ctx := context.Background()
	slog.Info("收到竞技场赛季结算奖励消息", "count", len(msg.GetRankers()))
	var mails []*store.Mail
	for _, ranker := range msg.GetRankers() {
		cfg := s.tables.ArenaSeasonReward.GetReward(ranker.GetRank())
		if cfg == nil {
			slog.Error("arena season reward config missing", "rank", ranker.GetRank())
			continue
		}
		m, err := s.newArenaSettleMail(ctx, ranker.GetPlayerId(), MailTemplateArenaSeason, cfg.Rewards, GameCauseArenaSeasonReward)
		if err != nil {
			slog.Error("arena season settle newMail failed", "player", ranker.GetPlayerId(), "err", err)
			continue
		}
		mails = append(mails, m)
	}
	if err := s.sendMails(ctx, mails, NoticeNormal); err != nil {
		slog.Error("arena season settle sendMails failed", "err", err)
	}
}

// ---------- arena battle (ArenaBattleProcessor) ----------

func (s *Service) getArenaBattleContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.arenaCtx[pid]
}

func (s *Service) setArenaBattleContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.arenaCtx[pid] = bc
	s.currBattle[pid] = bc
}

func (s *Service) removeArenaBattleContext(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.arenaCtx, pid)
}

func (s *Service) onArenaLogout(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.arenaCtx, pid)
	if cur := s.currBattle[pid]; cur != nil && cur.battleType == BattleTypeArena {
		delete(s.currBattle, pid)
	}
}

// enterArenaBattle ports ArenaBattleProcessor enter/canEnter/doEnterSetParam.
func (s *Service) enterArenaBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	var params pb.PbArenaBattleParam
	_ = proto.Unmarshal(req.GetBattleParams(), &params)
	if s.getArenaBattleContext(pid) != nil {
		return nil, bizerr.New(bizerr.TowerChallenging)
	}
	result, resultMain, err := s.updateFormation(ctx, pid, BattleTypeArena, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	bc := s.newBattleContext(pid, BattleTypeArena, req.GetMapId())
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	bc.startTime = time.Now().UnixMilli()
	s.setArenaBattleContext(pid, bc)

	resp := &pb.EnterBattleResponse{
		BattleType:   req.GetBattleType(),
		MapId:        req.GetMapId(),
		MainHero:     bc.mainHeroIdentity,
		BattleParams: bc.clientParams,
		Type:         req.GetType(),
	}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// arenaHasThisZone ports ArenaBattleProcessor.hasThisZone.
func (s *Service) arenaHasThisZone(ctx context.Context, c *battleContext, zoneID int32) error {
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, c.playerID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(arenaPlayer.TemplateFighterJSON) == "" {
		return bizerr.New(bizerr.ArenaFighterNull)
	}
	return nil
}

// getArenaZoneInfo ports ArenaBattleProcessor.getZoneInfo (hardcoded scene
// 1001).
func (s *Service) getArenaZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	cfg := s.tables.SceneZone.Get(1001, zoneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	mapData := s.tables.Maps.Get(cfg.MapData)
	return s.buildZone(ctx, c, zoneID, mapData)
}

// arenaSpecialRefreshMonsters ports ArenaBattleProcessor.specialRefreshMonster.
func (s *Service) arenaSpecialRefreshMonsters(ctx context.Context, c *battleContext) ([]*battleSprite, error) {
	arenaPlayer, err := s.getArenaPlayerEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(arenaPlayer.TemplateFighterJSON) == "" {
		return nil, bizerr.New(bizerr.ArenaFighterNull)
	}
	fighter := &xjson.TemplateFighter{}
	if err := json.Unmarshal([]byte(arenaPlayer.TemplateFighterJSON), fighter); err != nil {
		return nil, err
	}
	spriteType := fighter.Type
	if spriteType != spriteHero && spriteType != spriteMonster {
		spriteType = spriteMonster
	}
	out := make([]*battleSprite, 0, len(fighter.Sprites))
	for _, ts := range fighter.Sprites {
		sp := s.spawnFromTemplate(c, ts, teamDef, spriteType)
		out = append(out, sp)
	}
	return out, nil
}

// spawnFromTemplate ports BattleContext.spawnFromTemplate: hp = panelAttr.maxHp
// and battleAttr.merge(panelAttr) from a zero attr; position is not copied.
func (s *Service) spawnFromTemplate(c *battleContext, ts xjson.TemplateSprite, side, spriteType int32) *battleSprite {
	panel := xjsonBattleAttrToPB(ts.PanelAttr)
	attr := &pb.PbBattleAttr{}
	battleAttrMerge(attr, panel)
	return &battleSprite{
		ID:         c.nextID(),
		SpriteType: spriteType,
		Identity:   ts.Identity,
		Level:      ts.Level,
		Side:       side,
		Element:    0,
		ConfigID:   0,
		Alive:      true,
		HP:         panel.MaxHp,
		Attr:       attr,
		panelMaxHp: panel.MaxHp,
	}
}

// arenaOnKillSprite ports ArenaBattleProcessor.onKillSprite.
func (s *Service) arenaOnKillSprite(c *battleContext, spriteIDs []int32) []*pb.PbKillSprite {
	var out []*pb.PbKillSprite
	for _, id := range spriteIDs {
		sp := c.allSprites[id]
		if sp == nil {
			continue
		}
		sp.Alive = false
		out = append(out, &pb.PbKillSprite{Id: sp.ID, RebornTime: -1})
	}
	return out
}

// checkArenaBattleEnd ports ArenaBattleProcessor.checkBattleEnd.
func (s *Service) checkArenaBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	battleTime := int64(60000)
	if cfg := s.tables.BattleType.Get(BattleTypeArena); cfg != nil {
		battleTime = cfg.BattleTime
	} else {
		slog.Warn("BattleType config missing for ARENA(10), using 60000ms fallback")
	}
	endTime := time.Now().UnixMilli() - c.startTime
	if isTeamAllDeadNoReborn(c.atkTeam) || endTime > battleTime {
		s.removeArenaBattleContext(c.playerID)
		s.returnToMainlineScene(c.playerID)

		arenaPlayer, err := s.getArenaPlayerEntity(ctx, c.playerID)
		if err != nil {
			return nil, err
		}
		arenaPlayer.ChallengeNum++
		arenaPlayer.TemplateFighterJSON = ""
		if err := s.arenaPlayers.Update(ctx, arenaPlayer); err != nil {
			return nil, err
		}
		player, err := s.players.GetByID(ctx, c.playerID)
		if err != nil {
			return nil, err
		}
		if player == nil {
			return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(c.playerID))
		}
		var rpcResp pb.ArenaBattleEndRpcResponse
		if s.cross == nil {
			return nil, bizerr.New(bizerr.RequestFailed)
		}
		// Java quirk: the losing branch also sends result=2.
		if err := s.cross.WritePlayerSync(player.ID, 0, int32(pb.ArenaBattleEndRpcRequest_ID), &pb.ArenaBattleEndRpcRequest{
			PlayerId: player.ID,
			ServerId: player.ServerID,
			Result:   2,
		}, &rpcResp); err != nil {
			return nil, err
		}
		raw, _ := proto.Marshal(&pb.PbArenaBattleResult{BattleTime: endTime, Score: rpcResp.Score})
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL, Data: raw}, nil
	}
	if !isTeamAllDeadNoReborn(c.defTeam) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}

	arenaPlayer, err := s.getArenaPlayerEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	arenaPlayer.CompetitorsJSON = "[]"
	arenaPlayer.ChallengeNum++
	arenaPlayer.TemplateFighterJSON = ""
	if err := s.arenaPlayers.Update(ctx, arenaPlayer); err != nil {
		return nil, err
	}
	player, err := s.players.GetByID(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(c.playerID))
	}
	var rpcResp pb.ArenaBattleEndRpcResponse
	if s.cross == nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	// Java quirk: the winning branch also sends result=2.
	if err := s.cross.WritePlayerSync(player.ID, 0, int32(pb.ArenaBattleEndRpcRequest_ID), &pb.ArenaBattleEndRpcRequest{
		PlayerId: player.ID,
		ServerId: player.ServerID,
		Result:   2,
	}, &rpcResp); err != nil {
		return nil, err
	}
	s.removeArenaBattleContext(c.playerID)
	s.returnToMainlineScene(c.playerID)
	raw, _ := proto.Marshal(&pb.PbArenaBattleResult{BattleTime: endTime, Score: rpcResp.Score})
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WIN, Data: raw}, nil
}
