package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Handbook book types (HandbookCatalog.type).
const (
	handbookTypeTotal   int32 = 0 // 总览（积分/进度奖励/套装记录）
	handbookTypeHero    int32 = 1 // 英雄图鉴
	handbookTypeMonster int32 = 2 // 怪物图鉴
)

// bookDetail mirrors Java module.handbook.struct.BookDetail.
type bookDetail struct {
	Identity int32 `json:"identity"`
	Level    int32 `json:"level"`
	RewardLv int32 `json:"rewardLv"`
}

func parseBookDetails(raw string) map[int32]*bookDetail {
	out := map[int32]*bookDetail{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*bookDetail{}
	}
	for k, v := range out {
		if v == nil {
			delete(out, k)
		}
	}
	return out
}

func encodeBookDetails(m map[int32]*bookDetail) string {
	if m == nil {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func parseSuits(raw string) []int32 {
	if raw == "" {
		return nil
	}
	var list []int32
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	return list
}

func encodeSuits(suits []int32) string {
	if len(suits) == 0 {
		return "[]"
	}
	out := append([]int32(nil), suits...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	b, err := json.Marshal(out)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func containsInt32(list []int32, v int32) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// getHandbookEntities ports HandbookService.getEntities(ownerId): returns all
// books of a player, lazily inserting one row per configured book type.
func (s *Service) getHandbookEntities(ctx context.Context, pid int64) ([]*store.HandBook, error) {
	books, err := s.handBooks.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	types := s.tables.HandbookCatalog.Types()
	if len(books) != len(types) {
		bookMap := make(map[int32]*store.HandBook, len(books))
		for _, b := range books {
			bookMap[b.Identity] = b
		}
		for _, typ := range types {
			if bookMap[typ] != nil {
				continue
			}
			cfgs := s.tables.HandbookCatalog.GetInTypeCollector(typ)
			if len(cfgs) == 0 {
				continue
			}
			cfg := cfgs[0]
			book := &store.HandBook{
				Pid:             pid,
				Identity:        cfg.Type,
				Name:            cfg.GroupName,
				BookDetailsJSON: "{}",
				SuitsJSON:       "[]",
			}
			if err := s.handBooks.Insert(ctx, book); err != nil {
				if store.IsDuplicateKey(err) {
					existing, gerr := s.handBooks.GetByPidAndIdentity(ctx, pid, typ)
					if gerr != nil {
						return nil, gerr
					}
					if existing != nil {
						books = append(books, existing)
					}
					continue
				}
				return nil, err
			}
			books = append(books, book)
		}
	}
	return books, nil
}

// getHandbookEntity ports HandbookService.getEntity(playerId, identity):
// repository getByKeys, nil when absent.
func (s *Service) getHandbookEntity(ctx context.Context, pid int64, identity int32) (*store.HandBook, error) {
	return s.handBooks.GetByPidAndIdentity(ctx, pid, identity)
}

// handbookBookElements collects every element identity that belongs to a book
// type (HandbookHandler.levelUp/identityReward).
func (s *Service) handbookBookElements(bookType int32) map[int32]bool {
	elements := map[int32]bool{}
	for _, cfg := range s.tables.HandbookCatalog.GetInTypeCollector(bookType) {
		elementCfgs := s.tables.HandbookIdentity.FindInCatalogCollector(cfg.ID)
		if elementCfgs == nil {
			continue
		}
		for _, e := range elementCfgs {
			elements[e.ID] = true
		}
	}
	return elements
}

func buildPbHandbook(book *store.HandBook) *pb.PbHandbook {
	out := &pb.PbHandbook{
		Identity: book.Identity,
		Point:    book.Point,
		RewardLv: book.RewardLv,
	}
	details := parseBookDetails(book.BookDetailsJSON)
	ids := make([]int32, 0, len(details))
	for id := range details {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		d := details[id]
		out.Details = append(out.Details, &pb.PbBookDetail{
			Identity: d.Identity,
			Level:    d.Level,
			RewardLv: d.RewardLv,
		})
	}
	suits := parseSuits(book.SuitsJSON)
	if len(suits) > 0 {
		out.Suits = append(out.Suits, suits...)
		sort.Slice(out.Suits, func(i, j int) bool { return out.Suits[i] < out.Suits[j] })
	}
	return out
}

// handbookAttrSystem ports HandbookFightingService (FightingScope.HANDBOOK):
// handbook element levels and activated suits contribute to troop attributes.
type handbookAttrSystem struct{}

func (handbookAttrSystem) scope() fightingScope { return scopeHandbook }

func (handbookAttrSystem) calculateAttr(context.Context, *Service, *store.Hero, *pb.PbBattleAttr) {
}

func (handbookAttrSystem) calculateTroopAttr(ctx context.Context, s *Service, playerID int64, out *pb.PbBattleAttr) {
	books, err := s.getHandbookEntities(ctx, playerID)
	if err != nil {
		slog.Error("handbook troop attr: list books failed", "playerID", playerID, "err", err)
		return
	}
	for _, book := range books {
		details := parseBookDetails(book.BookDetailsJSON)
		for _, detail := range details {
			elementCfg := s.tables.HandbookIdentity.Get(detail.Identity)
			if elementCfg == nil {
				slog.Warn("handbook troop attr: element config not found", "element", detail.Identity)
				continue
			}
			if detail.Level <= 0 {
				continue
			}
			levelCfg := s.tables.HandbookLevel.Find(elementCfg.Quality, elementCfg.UpType, detail.Level)
			if levelCfg == nil {
				slog.Warn("handbook troop attr: level config not found", "element", detail.Identity, "level", detail.Level)
				continue
			}
			battleAttrAddKeyvs(out, levelCfg.Attrs)
		}
	}
	// 添加套装属性
	handbook0, err := s.getHandbookEntity(ctx, playerID, handbookTypeTotal)
	if err != nil {
		slog.Error("handbook troop attr: load total book failed", "playerID", playerID, "err", err)
		return
	}
	if handbook0 == nil {
		return
	}
	for _, suitID := range parseSuits(handbook0.SuitsJSON) {
		suitCfg := s.tables.HandbookSuit.Get(suitID)
		if suitCfg == nil {
			slog.Warn("handbook troop attr: suit config not found", "suit", suitID)
			continue
		}
		battleAttrAddKeyvs(out, suitCfg.Attrs)
	}
}

// PushHandbook ports HandbookHandler.pushInfo: HandbookInfoResponse (3900001,
// DETAIL).
func (s *Service) PushHandbook(ctx context.Context, playerID int64) (proto.Message, error) {
	books, err := s.getHandbookEntities(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.HandbookInfoResponse{}
	for _, book := range books {
		resp.Handbooks = append(resp.Handbooks, buildPbHandbook(book))
	}
	return resp, nil
}

// HandbookLevelUp ports HandbookHandler.levelUp (3900002).
func (s *Service) HandbookLevelUp(ctx context.Context, pid int64, bookIdentity, eleIdentity int32) (*pb.HandbookLevelUpResponse, error) {
	book, err := s.getHandbookEntity(ctx, pid, bookIdentity)
	if err != nil {
		return nil, err
	}
	if book == nil {
		return nil, bizerr.New(bizerr.ErrorParam, fmt.Sprint(bookIdentity))
	}
	elements := s.handbookBookElements(book.Identity)
	if !elements[eleIdentity] {
		return nil, bizerr.New(bizerr.HandbookNoElement)
	}
	details := parseBookDetails(book.BookDetailsJSON)
	detail := details[eleIdentity]
	if detail == nil {
		detail = &bookDetail{Identity: eleIdentity}
		details[detail.Identity] = detail
	}
	elementCfg := s.tables.HandbookIdentity.Get(detail.Identity)
	if elementCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	levelCfg := s.tables.HandbookLevel.Find(elementCfg.Quality, elementCfg.UpType, detail.Level+1)
	if levelCfg == nil {
		return nil, bizerr.New(bizerr.HandbookMaxLv)
	}
	switch book.Identity {
	case handbookTypeHero:
		// 英雄图鉴
		if levelCfg.UpType == 1 {
			hero, err := s.heroes.GetByPidAndIdentity(ctx, pid, eleIdentity)
			if err != nil {
				return nil, err
			}
			if hero == nil {
				return nil, bizerr.New(bizerr.HeroNotExist)
			}
			if hero.Level < levelCfg.NeedLevel {
				return nil, bizerr.New(bizerr.HandbookLevelUpUnreach)
			}
		} else {
			cost := []design.Item{{Item: elementCfg.ID, Num: int64(levelCfg.NeedCost)}}
			if _, err := s.ThingCost(ctx, pid, cost, NoticeSilent); err != nil {
				return nil, err
			}
		}
		detail.Level++
		book.BookDetailsJSON = encodeBookDetails(details)
		if err := s.handBooks.Update(ctx, book); err != nil {
			return nil, err
		}
	case handbookTypeMonster:
		// 怪物图鉴
		cost := []design.Item{{Item: elementCfg.ID, Num: int64(levelCfg.NeedCost)}}
		if _, err := s.ThingCost(ctx, pid, cost, NoticeSilent); err != nil {
			return nil, err
		}
		detail.Level++
		book.BookDetailsJSON = encodeBookDetails(details)
		if err := s.handBooks.Update(ctx, book); err != nil {
			return nil, err
		}
	default:
		// 图鉴类型 3/4：Java TODO 无操作
	}
	if err := s.calculateAllHeroAttr(ctx, pid, GameCauseHandbookLevelUp); err != nil {
		return nil, err
	}
	return &pb.HandbookLevelUpResponse{Handbooks: []*pb.PbHandbook{buildPbHandbook(book)}}, nil
}

// HandbookTakeReward ports HandbookHandler.takeReward (3900003).
func (s *Service) HandbookTakeReward(ctx context.Context, pid int64) (*pb.HandbookTakeRewardResponse, error) {
	// 只有总览里面有进度积分奖励
	handbook, err := s.getHandbookEntity(ctx, pid, handbookTypeTotal)
	if err != nil {
		return nil, err
	}
	if handbook == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	rewardLv := handbook.RewardLv + 1
	processorCfg := s.tables.HandbookProcessor.Get(rewardLv)
	if processorCfg == nil {
		// Java getOrThrow -> DesignNotFound（HANDBOOK_MAX_PROCESSOR 的判空不会走到）
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if handbook.Point < processorCfg.NeedPoint {
		return nil, bizerr.New(bizerr.HandbookPointLack)
	}
	handbook.RewardLv++
	if err := s.handBooks.Update(ctx, handbook); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, processorCfg.Rewards, NoticeNormal, GameCauseHandbookReward, ""); err != nil {
		return nil, err
	}
	return &pb.HandbookTakeRewardResponse{
		BookIdentity: handbook.Identity,
		RewardLv:     handbook.RewardLv,
	}, nil
}

// HandbookIdentityReward ports HandbookHandler.identityReward (3900004).
func (s *Service) HandbookIdentityReward(ctx context.Context, pid int64, bookIdentity, eleIdentity int32) (*pb.HandbookIdentityRewardResponse, error) {
	book, err := s.getHandbookEntity(ctx, pid, bookIdentity)
	if err != nil {
		return nil, err
	}
	if book == nil {
		return nil, bizerr.New(bizerr.ErrorParam, fmt.Sprint(bookIdentity))
	}
	elements := s.handbookBookElements(book.Identity)
	if !elements[eleIdentity] {
		return nil, bizerr.New(bizerr.HandbookNoElement)
	}
	details := parseBookDetails(book.BookDetailsJSON)
	detail := details[eleIdentity]
	if detail == nil {
		return nil, bizerr.New(bizerr.HandbookRewardLimit)
	}
	if detail.RewardLv >= detail.Level {
		return nil, bizerr.New(bizerr.HandbookRewardTook)
	}
	elementCfg := s.tables.HandbookIdentity.Get(detail.Identity)
	if elementCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	levelCfg := s.tables.HandbookLevel.Find(elementCfg.Quality, elementCfg.UpType, detail.RewardLv+1)
	if levelCfg == nil {
		return nil, bizerr.New(bizerr.HandbookMaxLv)
	}
	detail.RewardLv++
	book.BookDetailsJSON = encodeBookDetails(details)
	if err := s.handBooks.Update(ctx, book); err != nil {
		return nil, err
	}
	handbook0, err := s.getHandbookEntity(ctx, pid, handbookTypeTotal)
	if err != nil {
		return nil, err
	}
	if handbook0 == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	handbook0.Point += levelCfg.Point
	if err := s.handBooks.Update(ctx, handbook0); err != nil {
		return nil, err
	}
	return &pb.HandbookIdentityRewardResponse{
		BookIdentity: book.Identity,
		EleIdentity:  detail.Identity,
		RewardLv:     detail.RewardLv,
		Point:        handbook0.Point,
	}, nil
}

// HandbookSuitActive ports HandbookHandler.activeSuit (3900005).
func (s *Service) HandbookSuitActive(ctx context.Context, pid int64, suitID int32) (*pb.HandbookSuitActiveResponse, error) {
	suitCfg := s.tables.HandbookSuit.Get(suitID)
	if suitCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	handbook0, err := s.getHandbookEntity(ctx, pid, handbookTypeTotal)
	if err != nil {
		return nil, err
	}
	if handbook0 == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	suits := parseSuits(handbook0.SuitsJSON)
	if containsInt32(suits, suitCfg.ID) {
		return nil, bizerr.New(bizerr.HandbookSuitActived)
	}
	elementCfgs := s.tables.HandbookIdentity.FindInSuitCollector(suitCfg.ID)
	if elementCfgs == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	active := true
	for _, elementCfg := range elementCfgs {
		catalogCfg := s.tables.HandbookCatalog.Get(elementCfg.Catalog)
		if catalogCfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		book, err := s.getHandbookEntity(ctx, pid, catalogCfg.Type)
		if err != nil {
			return nil, err
		}
		if book == nil {
			active = false
			break
		}
		details := parseBookDetails(book.BookDetailsJSON)
		detail := details[elementCfg.ID]
		if detail == nil || detail.Level <= 0 {
			active = false
			break
		}
	}
	if !active {
		return nil, bizerr.New(bizerr.HandbookSuitLack)
	}
	suits = append(suits, suitCfg.ID)
	handbook0.SuitsJSON = encodeSuits(suits)
	if err := s.handBooks.Update(ctx, handbook0); err != nil {
		return nil, err
	}
	if err := s.calculateAllHeroAttr(ctx, pid, GameCauseHandbookSuit); err != nil {
		return nil, err
	}
	return &pb.HandbookSuitActiveResponse{SuitId: suitCfg.ID}, nil
}
