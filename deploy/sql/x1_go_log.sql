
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
DROP TABLE IF EXISTS `achievement_point_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `achievement_point_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='成就点数日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `day_point_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `day_point_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='日常活跃度日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `diamond_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `diamond_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='钻石日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `equip_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `equip_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `instance_id` bigint DEFAULT '0' COMMENT '实物的ID',
  `instance_data` text COMMENT '实物的数据',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='装备日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `evil_catalog_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evil_catalog_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='妖录日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `evil_speedup_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evil_speedup_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='炼狱积分日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `gold_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gold_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='金币日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `guide_dot`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `guide_dot` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `guide_id` int DEFAULT '0' COMMENT '指引ID',
  `guide_name` varchar(255) DEFAULT '' COMMENT '指引名称',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `step` int DEFAULT '0' COMMENT '步骤',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='引导打点表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `hero_fighting_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `hero_fighting_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `hero_id` bigint DEFAULT '0' COMMENT '英雄ID',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='英雄战力变化日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `hero_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `hero_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='英雄日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `item_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `item_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='道具日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `ori_mail_id` bigint DEFAULT '0' COMMENT '原邮件ID',
  `owner_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '玩家名字',
  `template` int DEFAULT '0' COMMENT '邮件模板ID',
  `title_args` varchar(2500) DEFAULT '' COMMENT '标题参数',
  `content_args` varchar(2500) DEFAULT '' COMMENT '内容参数',
  `attachment` varchar(2500) DEFAULT '' COMMENT '附件',
  `read` char(5) DEFAULT 'false' COMMENT '是否已读',
  `receive` char(5) DEFAULT 'false' COMMENT '是否已领',
  `expire_time` datetime DEFAULT NULL COMMENT '到期时间',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `from_pool_id` bigint DEFAULT '0' COMMENT '来自哪个系统邮件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='邮件日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mainline_boss_dot`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mainline_boss_dot` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `boss_id` int DEFAULT '0' COMMENT '领主ID',
  `boss_name` varchar(255) DEFAULT '' COMMENT '领主名称',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `fighting` bigint DEFAULT '0' COMMENT '战斗力',
  `timing` int DEFAULT '0' COMMENT '时机',
  `level` int DEFAULT '0' COMMENT '领主等级',
  PRIMARY KEY (`id`),
  KEY `boss_id` (`boss_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='主线BOSS打点表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mainline_fog_dot`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mainline_fog_dot` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `fog_id` int DEFAULT '0' COMMENT '迷雾ID',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `fighting` bigint DEFAULT '0' COMMENT '战斗力',
  `level` int DEFAULT '0' COMMENT '等级',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='主线迷雾解锁打点表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mainline_task_dot`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mainline_task_dot` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `task_id` int DEFAULT '0' COMMENT '任务ID',
  `task_name` varchar(255) DEFAULT '' COMMENT '任务名称',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `timing` int DEFAULT '0' COMMENT '打点时机',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='主线任务打点表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `meat_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `meat_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='肉日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mine_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mine_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='矿日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_create_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_create_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家名称',
  `device_type` varchar(10) DEFAULT '' COMMENT '客户端类型，ANDROID，IOS，H5',
  `born_time` datetime DEFAULT NULL COMMENT '创号时间',
  `ip` varchar(255) DEFAULT '' COMMENT '创号IP',
  `channel_id` int DEFAULT '0' COMMENT '渠道ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家创号日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_exp_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_exp_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `old_level` int DEFAULT '0' COMMENT '原等级',
  `curr_level` int DEFAULT '0' COMMENT '当前等级',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家经验日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_fighting_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_fighting_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家战斗力变化日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_login_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_login_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家名称',
  `level` int DEFAULT '0' COMMENT '等级',
  `login_time` datetime DEFAULT NULL COMMENT '登录时间',
  `device_type` varchar(10) DEFAULT '' COMMENT '客户端类型，ANDROID，IOS，H5',
  `born_time` datetime DEFAULT NULL COMMENT '创号时间',
  `ip` varchar(255) DEFAULT '' COMMENT '登录IP',
  `channel_id` int DEFAULT '0' COMMENT '渠道ID',
  `create_pay` int DEFAULT '0' COMMENT '是否创号当天有充值',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家登录日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_online_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_online_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期时间',
  `time_period` int DEFAULT '0' COMMENT '时间段',
  `online_num` int DEFAULT '0' COMMENT '在线人数',
  `new_online_num` int DEFAULT '0' COMMENT '在线新人数',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='每5分钟打点的在线人数表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_recharge_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_recharge_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家名称',
  `level` int DEFAULT '0' COMMENT '等级',
  `recharge_time` datetime DEFAULT NULL COMMENT '充值时间',
  `born_time` datetime DEFAULT NULL COMMENT '创号时间',
  `channel_id` int DEFAULT '0' COMMENT '渠道ID',
  `money` bigint DEFAULT '0' COMMENT '真实支付金额',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家充值日志表，用于统计LTV';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_scatter_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_scatter_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `date` int DEFAULT '0' COMMENT '年月日',
  `time_period` int DEFAULT '0' COMMENT '时间段',
  `time_period_text` varchar(255) DEFAULT '' COMMENT '时间段文本',
  `online_num` int DEFAULT '0' COMMENT '时间段人数',
  `online_base` int DEFAULT '0' COMMENT '时间段基数',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家在线分布日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_time_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_time_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期时间',
  `time_period` varchar(255) DEFAULT '' COMMENT '时间段',
  `min_online` int DEFAULT '0' COMMENT '最低在线人数',
  `max_online` int DEFAULT '0' COMMENT '最高在线人数',
  `create_num` int DEFAULT '0' COMMENT '创建账号数',
  `login_num` int DEFAULT '0' COMMENT '登录账号数',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='分时注册与在线统计表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `promotion_control_end`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `promotion_control_end` (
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
  `control_id` bigint DEFAULT '0' COMMENT '原活动控制ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `config_id` int DEFAULT '0' COMMENT '使用的配置ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='已结束的活动控制表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `purgatory_points_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `purgatory_points_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='炼狱积分日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recruit_points_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recruit_points_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='招募积分日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recruit_prize_draw_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recruit_prize_draw_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一Id',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `multiple` int DEFAULT '0' COMMENT '招募的倍数',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='招募抽取次数日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recruit_refresh_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recruit_refresh_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一Id',
  `pid` bigint DEFAULT '0' COMMENT '玩家ID',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `refresh_type` int DEFAULT '0' COMMENT '刷新方式',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='招募手刷次数日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `server_resume_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `server_resume_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期',
  `player_num` bigint DEFAULT '0' COMMENT '总玩家数',
  `new_player_num` bigint DEFAULT '0' COMMENT '新玩家数',
  `login_player_num` bigint DEFAULT '0' COMMENT '登录玩家数',
  `login_num` bigint DEFAULT '0' COMMENT '登录次数',
  `old_login_num` bigint DEFAULT '0' COMMENT '去新登录玩家数',
  `recharge_num` bigint DEFAULT '0' COMMENT '充值金额',
  `recharge_player_num` bigint DEFAULT '0' COMMENT '充值人数',
  `recharge_for_diamond` bigint DEFAULT '0' COMMENT '直购钻石金额',
  PRIMARY KEY (`id`),
  UNIQUE KEY `date_str` (`date_str`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏汇总日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `village_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `village_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='村庄积分日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `week_point_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `week_point_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='周常活跃度日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `wood_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wood_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='木日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `zhan_ling_exp_log_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `zhan_ling_exp_log_202612` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `old_level` int DEFAULT '0' COMMENT '原等级',
  `curr_level` int DEFAULT '0' COMMENT '当前等级',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `owner_id` bigint DEFAULT '0' COMMENT '持有者ID',
  `owner_name` varchar(255) DEFAULT '' COMMENT '持有者名字',
  `thing_id` int DEFAULT '0' COMMENT '物品标识',
  `thing_name` varchar(255) DEFAULT '' COMMENT '物品名称',
  `delta` bigint DEFAULT '0' COMMENT '变化量',
  `curr` bigint DEFAULT '0' COMMENT '变化后的当前量',
  `game_cause` int DEFAULT '0' COMMENT '游戏事件',
  `game_cause_text` varchar(255) DEFAULT '' COMMENT '游戏事件',
  `time` datetime DEFAULT NULL COMMENT '发生时间',
  `remark` varchar(255) DEFAULT '' COMMENT '备注信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='战令经验日志表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

