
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
DROP TABLE IF EXISTS `arena_ranker`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `arena_ranker` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `cross_croup` int DEFAULT '0' COMMENT '跨服分组ID',
  `season` int DEFAULT '0' COMMENT '赛季',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `nick` varchar(255) DEFAULT '' COMMENT '昵称（仅用于看）',
  `server_id` int DEFAULT '0' COMMENT '玩家所在服务器ID',
  `score` bigint DEFAULT '0' COMMENT '积分',
  `daily_rank` int DEFAULT '0' COMMENT '每日结算时的排名',
  `season_rank` int DEFAULT '0' COMMENT '赛季结算时的排名',
  `robot` char(5) DEFAULT 'false' COMMENT '是不是机器人',
  `robot_nick` varchar(255) DEFAULT '' COMMENT '机器人名字',
  `robot_image` int DEFAULT '0' COMMENT '机器人形象',
  `robot_head` int DEFAULT '0' COMMENT '机器人头像',
  `robot_fighting` bigint DEFAULT '0' COMMENT '机器人战力',
  `monster_ids` varchar(500) DEFAULT '' COMMENT '怪物ID',
  `has_fight` char(5) DEFAULT 'false' COMMENT '是否有战斗过，区分有战斗过的1000分跟没有战斗过的1000分',
  `robot_cfg` int DEFAULT '0' COMMENT '机器人配置ID',
  PRIMARY KEY (`id`),
  UNIQUE KEY `cross_season_pid` (`cross_croup`,`season`,`player_id`) USING BTREE,
  KEY `cross_season` (`cross_croup`,`season`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='竞技场排行榜表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `arena_season`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `arena_season` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL COMMENT '跨服分区ID',
  `season` int DEFAULT '0' COMMENT '赛季',
  `tops` varchar(1000) DEFAULT '' COMMENT '上赛季前3',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='竞技场赛季表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `arena_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `arena_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '跨服分区ID',
  `settle_time` datetime DEFAULT NULL COMMENT '赛季结算时间',
  `daily_time` datetime DEFAULT NULL COMMENT '每日结算时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='竞技场系统表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `chat_cross`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `chat_cross` (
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
  `group_id` int DEFAULT '0' COMMENT '跨服分组ID',
  `game_server_id` int DEFAULT '0' COMMENT '服务器ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='跨服聊天信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `cross_group`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `cross_group` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL COMMENT '分区ID',
  `servers` text COMMENT '分组内的主服务器ID',
  `merge_servers` text COMMENT '分组内的合服服务器ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='跨服分组表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `cross_group_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `cross_group_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '系统ID',
  `next_group_time` datetime DEFAULT NULL COMMENT '下一次进行跨服分组的时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='跨服系统表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_server`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_server` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL COMMENT '服务器ID',
  `avg_fighting` bigint DEFAULT '0' COMMENT '平均战力',
  `open_time` datetime DEFAULT NULL COMMENT '开服时间',
  `open` char(5) DEFAULT 'false' COMMENT '是否已开服',
  `merge_to_server` int DEFAULT '0' COMMENT '合服至哪个服务器',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='服务器表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

