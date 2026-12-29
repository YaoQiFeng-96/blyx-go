
/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
DROP TABLE IF EXISTS `achievement`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `achievement` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `point` bigint DEFAULT '0' COMMENT '成就点数',
  `task_map` text COMMENT '成就任务列表',
  `over_tasks` text COMMENT '已经完结的成就',
  `point_reward_id` int DEFAULT '0' COMMENT '已经领取的成就点数奖励ID',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家成就任务表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `arena_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `arena_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `challenge_num` int DEFAULT '0' COMMENT '已挑战次数',
  `buy_num` int DEFAULT '0' COMMENT '已购买挑战次数',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `auto_refresh_time` bigint DEFAULT '0' COMMENT '自动刷新时间',
  `hand_refresh_time` bigint DEFAULT '0' COMMENT '手动刷新时间',
  `competitors` varchar(5000) DEFAULT '' COMMENT '待挑战者',
  `template_fighter` text COMMENT '将要挑战的对方阵容数据',
  `score` bigint DEFAULT '0' COMMENT '积分',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家竞技场数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `arena_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `arena_record` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `other_pid` bigint DEFAULT '0' COMMENT '对方玩家ID',
  `other_nick` varchar(255) DEFAULT '' COMMENT '昵称',
  `head` varchar(255) DEFAULT '' COMMENT '头像',
  `battle_time` bigint DEFAULT '0' COMMENT '战斗时间戳，毫秒',
  `result` int DEFAULT '0' COMMENT '1胜利，2失败',
  `score` int DEFAULT '0' COMMENT '积分增减',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='英雄信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `bag`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `bag` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `id_grid_map` text COMMENT '道具数据 K:道具id v:格子信息',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家背包表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `chat_world`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `chat_world` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '消息ID',
  `speaker_id` bigint DEFAULT '0' COMMENT '说话者ID',
  `speaker_nick` varchar(255) DEFAULT '' COMMENT '说话者昵称',
  `head` varchar(255) DEFAULT '' COMMENT '头像',
  `sex` int DEFAULT '0' COMMENT '性别',
  `content` varchar(255) DEFAULT '' COMMENT '聊天内容',
  `ori_content` varchar(255) DEFAULT '' COMMENT '聊天原始内容',
  `doubt` char(5) DEFAULT 'false' COMMENT '是否为可疑聊天内容',
  `level` int DEFAULT '0' COMMENT '等级',
  `vip_level` int DEFAULT '0' COMMENT 'vip等级',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='本服聊天表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `daily_task`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `daily_task` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `day_points` bigint DEFAULT '0' COMMENT '日常积分',
  `day_point_reward` varchar(255) DEFAULT '' COMMENT '已领日常活跃奖励',
  `daily_tasks` text COMMENT '日常任务列表',
  `daily_time` datetime DEFAULT NULL COMMENT '日重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='日常任务表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `day_recharge`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `day_recharge` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `buy_all` char(5) DEFAULT 'false' COMMENT '一键购买',
  `free_reward` char(5) DEFAULT 'false' COMMENT '是否已领取免费好礼',
  `day_recharge` varchar(255) DEFAULT '' COMMENT '散买商品列表',
  `daily_time` datetime DEFAULT NULL COMMENT '重置时间',
  `buy_round` int DEFAULT '0' COMMENT '当前可购轮次',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='每日首充表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `dungeon`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `dungeon` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `normal_dungeons` varchar(255) DEFAULT '' COMMENT '日常副本通已关ID',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='地下城表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `equip`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `equip` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `identity` int DEFAULT '0' COMMENT '装备ID',
  `name` varchar(255) DEFAULT '' COMMENT '装备名称',
  `wear` char(5) DEFAULT 'false' COMMENT '是否穿戴',
  `lock` char(5) DEFAULT 'false' COMMENT '是否锁定',
  `appraise` char(5) DEFAULT 'false' COMMENT '是否已鉴定',
  `score` bigint DEFAULT '0' COMMENT '评分',
  `sub_attrs` varchar(300) DEFAULT '' COMMENT '附加属性',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='装备表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `equip_wear`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `equip_wear` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `wearing` varchar(500) DEFAULT '' COMMENT '穿戴列表（部位：装备唯一ID）',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='装备穿戴表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `evil`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evil` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家id',
  `identity` int DEFAULT '0' COMMENT '妖ID',
  `level` int DEFAULT '0' COMMENT '阶',
  `fragment` bigint DEFAULT '0' COMMENT '碎片数量',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='妖录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `evil_furnace`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evil_furnace` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `speed_up_time` bigint DEFAULT '0' COMMENT '加速时间/分',
  `refine_detail` varchar(1000) DEFAULT '' COMMENT '炼妖详情',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='炼妖炉';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `first_recharge`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `first_recharge` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `recharge_datas` varchar(5000) DEFAULT '' COMMENT '首充数据',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='首充表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `forbid_list`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `forbid_list` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '唯一ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  PRIMARY KEY (`id`),
  UNIQUE KEY `openid` (`open_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='封禁账号表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `formation`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `formation` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type` int DEFAULT '0' COMMENT '战斗类型',
  `main_hero_identity` int DEFAULT '0' COMMENT '主英雄ID',
  `positions` varchar(500) DEFAULT '' COMMENT '布阵英雄（英雄标识-位置）',
  `fighting` bigint DEFAULT '0' COMMENT '战斗力',
  `equip_fighting` bigint DEFAULT '0' COMMENT '装备提供的战斗力',
  `manual_change` char(5) DEFAULT 'false' COMMENT '是否玩家修改过',
  `max_fighting` bigint DEFAULT '0' COMMENT '历史最高战斗力',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_type` (`pid`,`type`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='上阵信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `golden_pig`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `golden_pig` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `max_stage` int DEFAULT '0' COMMENT '已经通关的层级',
  `challenge_num` int DEFAULT '0' COMMENT '今天已挑战次数',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `init_ticket` char(5) DEFAULT 'false' COMMENT '是否已获取初始化的门票',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家黄金猪表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `hand_book`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `hand_book` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `identity` int DEFAULT '0' COMMENT '图鉴标识（图鉴类型），总览的积分记录在类型0的数据中',
  `name` varchar(255) DEFAULT '' COMMENT '图鉴名称',
  `point` int DEFAULT '0' COMMENT '进度积分',
  `book_details` text COMMENT '图鉴详情，记录等级',
  `reward_lv` int DEFAULT '0' COMMENT '已经领取到的进度奖励等级',
  `suits` varchar(255) DEFAULT '' COMMENT '已经激活的套装',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_identity` (`pid`,`identity`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='图鉴表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `hero`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `hero` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `identity` int DEFAULT '0' COMMENT '英雄标识',
  `name` varchar(255) DEFAULT '' COMMENT '英雄名称',
  `level` int DEFAULT '0' COMMENT '英雄等级',
  `awaken_level` int DEFAULT '0' COMMENT '觉醒等级',
  `fragment` bigint DEFAULT '0' COMMENT '碎片数量',
  `his_fragment` bigint DEFAULT '0' COMMENT '历史获得碎片数量',
  `fighting` bigint DEFAULT '0' COMMENT '战斗力',
  `equip_fighting` bigint DEFAULT '0' COMMENT '装备提供的战力',
  `relic_fighting` bigint DEFAULT '0' COMMENT '遗物提供的战力',
  `panel_attr` varchar(3000) DEFAULT '' COMMENT '面板属性',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_identity` (`pid`,`identity`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='英雄信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `hero_troop`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `hero_troop` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `troop_attr` varchar(2500) DEFAULT '' COMMENT '团队面板属性',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家英雄团队数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `home`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `home` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `store_lv` int DEFAULT '0' COMMENT '仓库等级，从0开始',
  `meat` bigint DEFAULT '0' COMMENT '肉',
  `wood` bigint DEFAULT '0' COMMENT '木',
  `mine` bigint DEFAULT '0' COMMENT '矿',
  `producers` varchar(300) DEFAULT '' COMMENT '资源产出池（产出池类型，数据）',
  `building_opening` text COMMENT '建筑激活交付数据',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家场景数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `login_sign`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `login_sign` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `login_day` int DEFAULT '0' COMMENT '已经领取完的登录奖励天数',
  `sign_day` int DEFAULT '0' COMMENT '已经领取完的登录奖励天数',
  `take_sign_reward` char(5) DEFAULT 'false' COMMENT '是否可以领取登录奖励',
  `take_login_reward` char(5) DEFAULT 'false' COMMENT '是否可以领取登录奖励',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家登录和签到表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '邮件自增ID',
  `receiver` bigint DEFAULT '0' COMMENT '玩家ID',
  `template` int DEFAULT '0' COMMENT '邮件模板ID',
  `title_args` varchar(500) DEFAULT '' COMMENT '标题参数',
  `content_args` varchar(5000) DEFAULT '' COMMENT '内容参数',
  `attachment` text COMMENT '附件',
  `read` char(5) DEFAULT 'false' COMMENT '是否已读',
  `receive` char(5) DEFAULT 'false' COMMENT '是否已领',
  `expire_time` datetime DEFAULT NULL COMMENT '到期时间',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `from_pool_id` bigint DEFAULT '0' COMMENT '来自哪个系统邮件',
  PRIMARY KEY (`id`),
  KEY `receiver` (`receiver`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='邮件表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `read_time` datetime DEFAULT NULL COMMENT '最后读取系统邮件的时间',
  `last_read_time` int DEFAULT '0' COMMENT '最后读取系统邮件的时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家邮件表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '邮件自增ID',
  `template` int DEFAULT '0' COMMENT '邮件模板ID',
  `belong` varchar(255) DEFAULT '' COMMENT '邮件类型 1全服邮件 2特定玩家邮件',
  `receivers` text COMMENT '收到邮件的玩家们ID',
  `server_ids` varchar(1000) DEFAULT '' COMMENT '对哪些服务器的玩家开放',
  `title_args` varchar(2500) DEFAULT '' COMMENT '标题参数',
  `content_args` varchar(2500) DEFAULT '' COMMENT '内容参数',
  `attachment` varchar(2500) DEFAULT '' COMMENT '附件',
  `expire_time` datetime DEFAULT NULL COMMENT '到期时间',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `from_id` bigint DEFAULT '0' COMMENT '后台邮件ID',
  `level` int DEFAULT '0' COMMENT '系统邮件能接受的玩家等级限制',
  `post_time` int DEFAULT '0' COMMENT '发送时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统邮件表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_system_result`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_system_result` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '后台邮件ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统邮件记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mainline_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mainline_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `curr_battle_type` int DEFAULT '0' COMMENT '玩家当前的任务类型',
  `curr_scene` int DEFAULT '0' COMMENT '玩家当前所在的场景',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `start_camp_time` bigint DEFAULT '0' COMMENT '开始露营的时间，单位毫秒',
  `camping` char(5) DEFAULT 'false' COMMENT '是否正在露营',
  `camp_time` bigint DEFAULT '0' COMMENT '已露营时间，单位毫秒',
  `camp_adv_end_time` bigint DEFAULT '0' COMMENT '高级露营结束时间，单位毫秒',
  `camp_adv_num` int DEFAULT '0' COMMENT '已进行高级露营次数',
  `camp_produces` varchar(5000) DEFAULT '' COMMENT '露营累计产出，仅用于展示',
  `revive_num` int DEFAULT '0' COMMENT '可复活次数',
  `kill_num` int DEFAULT '0' COMMENT '主线杀怪数量',
  `all_dead_num` int DEFAULT '0' COMMENT '主线野外全死次数',
  `treasure_num` int DEFAULT '0' COMMENT '拾取的宝箱数量',
  `boss_treasure` varchar(1000) DEFAULT '' COMMENT 'BOSS宝箱',
  `map_treasure` varchar(1000) DEFAULT '' COMMENT '是否有地图宝箱',
  `next_box_time` datetime DEFAULT NULL COMMENT '下一次出现时间宝箱的时间',
  `hang_opened` char(5) DEFAULT 'false' COMMENT '离线挂机功能是否已经开启',
  `hang_start_time` bigint DEFAULT '0' COMMENT '离线挂机开始时间',
  `hang_boss_id` int DEFAULT '0' COMMENT '离线挂机BossID',
  `has_hang_reward` char(5) DEFAULT 'false' COMMENT '是否有离线挂机奖励',
  `task` varchar(255) DEFAULT '' COMMENT '当前场景下的任务数据',
  `parallel_tasks` text COMMENT '并行任务数据',
  `finish_tasks` text COMMENT '已经完成的任务',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家场景数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mainline_scene`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mainline_scene` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `identity` int DEFAULT '0' COMMENT '场景标识ID',
  `max_stage` int DEFAULT '0' COMMENT '当前开启的最大场景阶段',
  `first_stages` varchar(255) DEFAULT '' COMMENT '已领取首通奖励的阶段',
  `curr_stage` int DEFAULT '0' COMMENT '当前进行挑战的场景阶级',
  `teleports` varchar(1000) DEFAULT '' COMMENT '已经开启的传送点',
  `opening_teleports` varchar(2000) DEFAULT '' COMMENT '正在开启的传送点',
  `fogs` text COMMENT '已经开启的区域',
  `opening_fogs` varchar(2000) DEFAULT '' COMMENT '正在开启的迷雾',
  `npcs` text COMMENT '已经完成缴纳的npc',
  `opening_npcs` varchar(2000) DEFAULT '' COMMENT '正在缴纳素材的npc',
  `dungeons` varchar(255) DEFAULT '' COMMENT '已经通关的场景副本',
  `portal_x` int DEFAULT '0' COMMENT '传送门X坐标',
  `portal_y` int DEFAULT '0' COMMENT '传送门Y坐标',
  `kill_monsters` varchar(2000) DEFAULT '' COMMENT '不需要再刷新出来的怪物ID',
  `open_next` char(5) DEFAULT 'false' COMMENT '是否已经开启下一场景',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_identity` (`pid`,`identity`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='场景信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `open_function`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `open_function` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `function_ids` varchar(5000) DEFAULT '' COMMENT '已开启的功能ID',
  `guides` varchar(5000) DEFAULT '' COMMENT '已完成的新手引导步骤',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='功能开启表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1001_zhan_ling_exp`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1001_zhan_ling_exp` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `type_name` varchar(255) DEFAULT '' COMMENT '活动类型名字',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `level` int DEFAULT '0' COMMENT '等级',
  `exp` bigint DEFAULT '0' COMMENT '经验值',
  `free_reward_lv` int DEFAULT '0' COMMENT '已领取到的免费奖励等级',
  `premium_reward_lv` int DEFAULT '0' COMMENT '已领取到的高级奖励等级',
  `buy_premium` char(5) DEFAULT 'false' COMMENT '是否已经购买高级通行证',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='经验类战令';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1002_zhan_ling_goal`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1002_zhan_ling_goal` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `type_name` varchar(255) DEFAULT '' COMMENT '活动类型名字',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `tasks` text COMMENT '目标任务数据',
  `premium_tasks` varchar(2000) DEFAULT '' COMMENT '已经领取高级奖励的任务ID',
  `buy_premium` char(5) DEFAULT 'false' COMMENT '是否已经购买高级通行证',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='经验类战令';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1004_tong_tian_ta_te_quan`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1004_tong_tian_ta_te_quan` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `tower_details` text COMMENT '奖励数据',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='通天塔特权';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1005_xian_shi_li_bao`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1005_xian_shi_li_bao` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT 'id',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `gift_id` int DEFAULT '0' COMMENT '礼包id',
  `buy` char(5) DEFAULT 'false' COMMENT '是否已购买',
  `end_time` datetime DEFAULT NULL COMMENT '结束时间',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='限时礼包';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1005_xslb_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1005_xslb_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `daily_limits` varchar(5000) DEFAULT '' COMMENT '每日触发次数限制',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `life_limits` varchar(5000) DEFAULT '' COMMENT '终生触发次数限制',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='限时礼包玩家数据';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1006_cheng_zhang_ji_jin`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1006_cheng_zhang_ji_jin` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `round` int DEFAULT '0' COMMENT '期数',
  `open` char(5) DEFAULT 'false' COMMENT '是否已购买本期基金',
  `reward_ids` varchar(255) DEFAULT '' COMMENT '已领取的奖励ID',
  PRIMARY KEY (`id`),
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='成长基金';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1007_qi_ri_mu_biao`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1007_qi_ri_mu_biao` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `opened` char(5) DEFAULT 'false' COMMENT '玩家是否已经达到开启该活动的条件',
  `day` int DEFAULT '0' COMMENT '当前所处天数',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `task_map` text COMMENT '任务数据',
  `end_time` datetime DEFAULT NULL COMMENT '活动结束时间',
  `stage_rewards` varchar(255) DEFAULT '' COMMENT '已经领取的阶段奖励',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='七日目标';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1008_chong_bang`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1008_chong_bang` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `type_name` varchar(255) DEFAULT '' COMMENT '活动名字（仅用于看）',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `score` bigint DEFAULT '0' COMMENT '分数',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_typeid` (`pid`,`type_id`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='冲榜活动玩家数据';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1009_zhi_gou`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1009_zhi_gou` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `limit_buys` varchar(5000) DEFAULT '' COMMENT '限购信息',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `weekly_time` datetime DEFAULT NULL COMMENT '每周重置时间',
  `monthly_time` datetime DEFAULT NULL COMMENT '每月重置时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_typeid` (`pid`,`type_id`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='直购活动';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1010_huo_dong_mu_biao`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1010_huo_dong_mu_biao` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `type_name` varchar(255) DEFAULT '' COMMENT '活动名字（仅用于看）',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `tasks` text COMMENT '任务数据',
  `reward_round` int DEFAULT '0' COMMENT '当前奖励轮数',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_typeid` (`pid`,`type_id`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动目标';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `p1011_mei_ri_chong_zhi`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `p1011_mei_ri_chong_zhi` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据唯一ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `type_name` varchar(255) DEFAULT '' COMMENT '活动名字（仅用于看）',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `recharge_value` bigint DEFAULT '0' COMMENT '当天充值金额',
  `can_reward_id` int DEFAULT '0' COMMENT '可以领取到的奖励ID',
  `take_rewards` varchar(255) DEFAULT '' COMMENT '已经领取过的奖励',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `reward_settle` char(5) DEFAULT 'false' COMMENT '当日奖励是否结算',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_typeid` (`pid`,`type_id`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='每日充值';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '玩家ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `nick` varchar(255) DEFAULT '' COMMENT '昵称',
  `head` varchar(255) DEFAULT '' COMMENT '头像',
  `image` int DEFAULT '0' COMMENT '形象',
  `sex` int DEFAULT '0' COMMENT '性别，0无性别，1男，2女',
  `level` int DEFAULT '0' COMMENT '等级',
  `exp` bigint DEFAULT '0' COMMENT '经验',
  `vip_level` int DEFAULT '0' COMMENT 'vip等级',
  `vip_exp` bigint DEFAULT '0' COMMENT 'vip经验',
  `gold` bigint DEFAULT '0' COMMENT '金币',
  `diamond` bigint DEFAULT '0' COMMENT '钻石',
  `fighting` bigint DEFAULT '0' COMMENT '战斗力',
  `change_name_num` int DEFAULT '0' COMMENT '修改名字的次数',
  `online` char(5) DEFAULT 'false' COMMENT '是否在线',
  `last_login_time` datetime DEFAULT NULL COMMENT '最后登录时间',
  `last_logout_time` datetime DEFAULT NULL COMMENT '最后登出时间',
  `forbid_end_time` datetime DEFAULT NULL COMMENT '封号结束时间',
  `buy_privilege` char(5) DEFAULT 'false' COMMENT '是否已购买特权',
  `daily_online` int DEFAULT '0' COMMENT '今日在线时长',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `login_ip` varchar(255) DEFAULT '' COMMENT '登录IP',
  `login_device_type` varchar(10) DEFAULT '' COMMENT '登录客户端类型，ANDROID，IOS，H5',
  `login_device_id` varchar(255) DEFAULT '' COMMENT '登录设备ID',
  `login_version` varchar(255) DEFAULT '' COMMENT '登录游戏版本号',
  `create_ip` varchar(255) DEFAULT '' COMMENT '创号IP',
  `create_device_type` varchar(10) DEFAULT '' COMMENT '创号客户端类型，ANDROID，IOS，H5',
  `create_device_id` varchar(255) DEFAULT '' COMMENT '创号设备ID',
  `create_channel` int DEFAULT '0' COMMENT '注册渠道',
  `create_pay` char(5) DEFAULT 'false' COMMENT '是否创号当天有充值',
  `lang_type` varchar(255) DEFAULT '' COMMENT '语言类型',
  PRIMARY KEY (`id`),
  UNIQUE KEY `openid_serverid` (`open_id`,`server_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_detail`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_detail` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `chat_cds` varchar(500) DEFAULT '' COMMENT '聊天冷却时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家杂项数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `privilege_boost`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `privilege_boost` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `privilege_list` varchar(500) DEFAULT '' COMMENT '特权ID',
  `vip_gift` varchar(500) DEFAULT '' COMMENT '已购买的vip等级礼包',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='特权加成表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `privilege_normal`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `privilege_normal` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `exp_pool` bigint DEFAULT '0' COMMENT '角色经验池',
  `datas` varchar(1000) DEFAULT '' COMMENT '特权数据',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='普通特权表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `promotion_control`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `promotion_control` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `logic_type` int DEFAULT '0' COMMENT '活动逻辑类型',
  `type_id` int DEFAULT '0' COMMENT '活动类型ID',
  `name` varchar(255) DEFAULT '' COMMENT '活动名字',
  `stage` varchar(255) DEFAULT '' COMMENT '活动所在阶段',
  `start_time` datetime DEFAULT NULL COMMENT '开始时间',
  `still_time` datetime DEFAULT NULL COMMENT '沉寂时间',
  `end_time` datetime DEFAULT NULL COMMENT '结束时间',
  `idle_time` datetime DEFAULT NULL COMMENT '空闲时间',
  `settled` char(5) DEFAULT 'false' COMMENT '是否已结算',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `turns` int DEFAULT '0' COMMENT '活动轮数',
  `config_id` int DEFAULT '0' COMMENT '使用的配置ID',
  `settle_turns` int DEFAULT '0' COMMENT '当前结算的活动轮数',
  `terminate` char(5) DEFAULT 'false' COMMENT '活动已经终结，不会再开',
  PRIMARY KEY (`id`),
  UNIQUE KEY `serverid_typeid` (`server_id`,`type_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动控制表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `purgatory`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `purgatory` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `round` int DEFAULT '0' COMMENT '赛季标识',
  `level` int DEFAULT '0' COMMENT '当前阶数',
  `attrs` text COMMENT '加成',
  `free_times` int DEFAULT '0' COMMENT '已使用免费加成次数',
  `plus_times` int DEFAULT '0' COMMENT '购买的剩余加成次数',
  `refine_times` int DEFAULT '0' COMMENT '洗练次数',
  `daily_time` datetime DEFAULT NULL COMMENT '日重置时间',
  `points` bigint DEFAULT '0' COMMENT '炼狱积分',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='炼狱轮回';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `purgatory_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `purgatory_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `server_id` int NOT NULL COMMENT '服务器ID',
  `round` int DEFAULT '0' COMMENT '赛季',
  `next_reset_time` datetime DEFAULT NULL COMMENT '下次重置时间',
  PRIMARY KEY (`server_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='炼狱轮回赛季表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `rank_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `rank_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `type_rewards` varchar(5000) DEFAULT '' COMMENT '类型和奖励领取情况',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='排行榜玩家奖励记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `rank_reward`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `rank_reward` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `type` int NOT NULL COMMENT '排行榜类型',
  `name` varchar(255) DEFAULT '' COMMENT '排行榜名称',
  `reward_id` int DEFAULT '0' COMMENT '奖励ID',
  `max_score` bigint DEFAULT '0' COMMENT '历史最高分',
  `first_reachs` text COMMENT '首位达成',
  PRIMARY KEY (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='排行榜奖励达成表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `ranker`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `ranker` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` varchar(255) NOT NULL COMMENT '唯一ID，排行榜类型_数据标识（玩家ID、公会ID等等）',
  `rank_type` int DEFAULT '0' COMMENT '排行榜类型',
  `rank_desc` varchar(255) DEFAULT '' COMMENT '排行榜类型描述',
  `entity_id` bigint DEFAULT '0' COMMENT '实体ID，不同排行榜，实体ID有不同语意',
  `name` varchar(255) DEFAULT '' COMMENT '实体的名字，只是用来在数据库上看的',
  `score` bigint DEFAULT '0' COMMENT '分数',
  `sub_score` bigint DEFAULT '0' COMMENT '二级分数',
  `time` bigint DEFAULT '0' COMMENT '进榜时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='排行榜表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` varchar(255) NOT NULL COMMENT '唯一ID',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家名称',
  `player_lv` int DEFAULT '0' COMMENT '玩家下单时的等级',
  `product_id` int DEFAULT '0' COMMENT '商品ID',
  `product_name` varchar(255) DEFAULT '' COMMENT '商品名称',
  `product_code` varchar(255) DEFAULT '' COMMENT '商品编码',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `pre_pay_money` bigint DEFAULT '0' COMMENT '预付金额',
  `pay_money` bigint DEFAULT '0' COMMENT '实付金额',
  `status` int DEFAULT '0' COMMENT '发货状态，0未处理，1成功，2失败',
  `give_time` datetime DEFAULT NULL COMMENT '发货时间',
  `backstage_order_id` varchar(255) DEFAULT '' COMMENT '回调时的后台订单号',
  `extra_info` varchar(255) DEFAULT '' COMMENT '透传参数',
  `product_data` varchar(1000) DEFAULT '' COMMENT '商品数据，由客户端传递',
  `test` char(5) DEFAULT 'false' COMMENT '是否测试订单',
  `virtual` char(5) DEFAULT 'false' COMMENT '是否虚拟订单（GM订单）',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='充值表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `total_pay` bigint DEFAULT '0' COMMENT '历史总支付金额（含虚拟充值）',
  `real_total_pay` bigint DEFAULT '0' COMMENT '真实历史总支付金额（不含虚拟充值）',
  `daily_pay` bigint DEFAULT '0' COMMENT '今日支付金额（含虚拟充值）',
  `real_daily_pay` bigint DEFAULT '0' COMMENT '真实今日支付金额（不含虚拟充值）',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `buy_products` text COMMENT '购买过的充值商品',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家充值数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recruit`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recruit` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `points` bigint DEFAULT '0' COMMENT '积分',
  `recruit_num` int DEFAULT '0' COMMENT '抽取次数',
  `stage` int DEFAULT '0' COMMENT '阶段',
  `stage_num` int DEFAULT '0' COMMENT '当前阶段召唤的次数',
  `stage_up_weight` char(5) DEFAULT 'false' COMMENT '当前阶段提升权重的机会是否已经使用',
  `recruit_data` varchar(600) DEFAULT '' COMMENT '抽卡列表',
  `discount_num` int DEFAULT '0' COMMENT '今日已使用折扣次数',
  `ad_free_num` int DEFAULT '0' COMMENT '已观看广告次数',
  `multiple` int DEFAULT '0' COMMENT '当前使用的倍数',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `last_refresh_time` bigint DEFAULT '0' COMMENT '上次刷新时间',
  `draw_nums` varchar(255) DEFAULT '' COMMENT '抽奖项已抽奖次数',
  `today_recruit` int DEFAULT '0' COMMENT '今天已抽奖次数',
  `hand_refresh` int DEFAULT '0' COMMENT '手动刷新次数',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='招募表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `server_info`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `server_info` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '服务器ID',
  `opened` char(5) DEFAULT 'false' COMMENT '是否已经开服',
  `maintain` char(5) DEFAULT 'false' COMMENT '是否维护中',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  `open_time` datetime DEFAULT NULL COMMENT '开服时间',
  `online_count_time` datetime DEFAULT NULL COMMENT '在线人数统计时间',
  `online_scatter_time` datetime DEFAULT NULL COMMENT '在线时长占比统计时间',
  `online_5minute_time` datetime DEFAULT NULL COMMENT '5分钟在线人数统计时间',
  `resume_count_time` datetime DEFAULT NULL COMMENT '游戏汇总统计时间',
  `heart_beat_time` datetime DEFAULT NULL COMMENT '心跳时间',
  `cross_ip` varchar(255) DEFAULT '' COMMENT '跨服IP',
  `cross_port` varchar(255) DEFAULT '' COMMENT '跨服端口',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='服务器信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `shop_player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `shop_player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT 'id',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `shop_id` int DEFAULT '0' COMMENT '商城Id',
  `increase_round` int DEFAULT '0' COMMENT '递增轮次',
  `product_detail` varchar(5000) DEFAULT '' COMMENT '商品详情',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='兑换商城记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `shop_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `shop_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `shop_id` int NOT NULL COMMENT '商城ID',
  `config_round` int DEFAULT '0' COMMENT '配置轮次',
  `increase_round` int DEFAULT '0' COMMENT '递增轮次',
  `next_reset` datetime DEFAULT NULL COMMENT '下次重置',
  PRIMARY KEY (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商店系统表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `tower`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `tower` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `normal_layer` int DEFAULT '0' COMMENT '普通塔已通关层数',
  `strength_layer` int DEFAULT '0' COMMENT '力量塔已通关层数',
  `agility_layer` int DEFAULT '0' COMMENT '敏捷塔已通关层数',
  `wisdom_layer` int DEFAULT '0' COMMENT '智力塔已通关层数',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='试练塔数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `training_camp`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `training_camp` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `max_peoples` int DEFAULT '0' COMMENT '高级训练解锁的上阵人数',
  `level` int DEFAULT '0' COMMENT '普通训练等级',
  `expert_level` int DEFAULT '0' COMMENT '高级训练等级',
  `daily_time` datetime DEFAULT NULL COMMENT '每日重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='训练营表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `treasure`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `treasure` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT 'id',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `shop_id` int DEFAULT '0' COMMENT '商城Id',
  `product_detail` varchar(500) DEFAULT '' COMMENT '商品详情',
  `limit_product_detail` varchar(500) DEFAULT '' COMMENT '终生限购商品详情',
  `period` int DEFAULT '0' COMMENT '当前期数',
  `next_reset_time` datetime DEFAULT NULL COMMENT '下次重置时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `pid_shopid` (`pid`,`shop_id`) USING BTREE,
  KEY `pid` (`pid`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='珍宝阁购买记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `village`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `village` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `level` int DEFAULT '0' COMMENT '最大关卡',
  `challenge_times` int DEFAULT '0' COMMENT '今日挑战次数',
  `round` int DEFAULT '0' COMMENT '赛季标识',
  `point` bigint DEFAULT '0' COMMENT '积分',
  `daily_time` datetime DEFAULT NULL COMMENT '日重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='村庄守卫';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `village_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `village_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `server_id` int NOT NULL COMMENT '服务器ID',
  `round` int DEFAULT '0' COMMENT '赛季',
  `next_reset_time` datetime DEFAULT NULL COMMENT '下次重置时间',
  PRIMARY KEY (`server_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='村庄守卫赛季表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `weekly_task`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `weekly_task` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `pid` bigint NOT NULL COMMENT '玩家ID',
  `week_points` bigint DEFAULT '0' COMMENT '周常积分',
  `week_point_reward` varchar(255) DEFAULT '' COMMENT '已领周常活跃奖励',
  `weekly_tasks` text COMMENT '周常任务列表',
  `weekly_time` datetime DEFAULT NULL COMMENT '周重置时间',
  PRIMARY KEY (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='周常任务表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

