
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
DROP TABLE IF EXISTS `api_doc`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `api_doc` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `href_url` varchar(255) DEFAULT '' COMMENT '链接地址',
  `comment` varchar(255) DEFAULT '' COMMENT '接口说明',
  `param_form` varchar(2000) DEFAULT '' COMMENT '参数格式',
  `return_form` varchar(2000) DEFAULT '' COMMENT '返回格式',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='接口说明';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `bulletin`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `bulletin` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '公告ID',
  `title` varchar(255) DEFAULT '' COMMENT '公告标题',
  `content` text COMMENT '公告内容',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏公告表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `client_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `client_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `level` varchar(255) DEFAULT '' COMMENT '日志级别',
  `title` varchar(255) DEFAULT '' COMMENT '标题、类别',
  `content` text COMMENT '日志信息',
  `player_id` varchar(255) DEFAULT '' COMMENT '玩家ID',
  `name` varchar(255) DEFAULT '' COMMENT '玩家名称',
  `data` text COMMENT '日志内容',
  `send` char(5) DEFAULT 'false' COMMENT '是否已发送给管理员',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='客户端日志';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `client_version`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `client_version` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名字',
  `version_code` int DEFAULT '0' COMMENT '版本编号',
  `server_type` int DEFAULT '0' COMMENT '服务器类型，1测试，2审核，3正式',
  `remote_url` varchar(255) DEFAULT '' COMMENT '远程地址',
  `resource_version` varchar(255) DEFAULT '' COMMENT '客户端资源版本号',
  `remark` varchar(255) DEFAULT '' COMMENT '备注',
  `pc_resource_version` varchar(255) DEFAULT '' COMMENT 'PC客户端资源版本号',
  `quick_url` varchar(255) DEFAULT '' COMMENT '快速通道地址',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channel_version` (`channel_id`,`version_code`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='客户端版本控制';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `dot_data_login_statistic`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `dot_data_login_statistic` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期字符串，yyyyMMdd',
  `req_res_url_begin` int DEFAULT '0' COMMENT '根据版本号请求资源路径',
  `req_res_url_sucess` int DEFAULT '0' COMMENT '根据版本号请求资源路径成功',
  `req_res_url_fail` int DEFAULT '0' COMMENT '根据版本号请求资源路径成功',
  `sdk_login_begin` int DEFAULT '0' COMMENT 'SDK开始登陆',
  `sdk_login_sucess` int DEFAULT '0' COMMENT 'SDK的登录成功',
  `sdk_login_fail` int DEFAULT '0' COMMENT 'SDK的登录失败',
  `req_server_verify_begin` int DEFAULT '0' COMMENT '请求服务器账号验证',
  `req_server_verify_sucess` int DEFAULT '0' COMMENT '请求服务器账号验证成功',
  `req_server_verify_fail` int DEFAULT '0' COMMENT '请求服务器账号验证失败',
  `req_server_list_begin` int DEFAULT '0' COMMENT '请求服务器列表',
  `req_server_list_sucess` int DEFAULT '0' COMMENT '请求服务器列表成功',
  `req_server_list_fail` int DEFAULT '0' COMMENT '请求服务器列表失败',
  `start_game` int DEFAULT '0' COMMENT '点击开始游戏',
  `req_socket_connect_sucess` int DEFAULT '0' COMMENT '向服务器socket连接成功',
  `req_socket_login_begin` int DEFAULT '0' COMMENT '向服务器发送登陆请求协议',
  `req_socket_login_sucess` int DEFAULT '0' COMMENT '向服务器发送登陆请求协议成功',
  `req_socket_login_fail` int DEFAULT '0' COMMENT '向服务器发送登陆请求协议失败',
  `create_succ` int DEFAULT '0' COMMENT '创号成功',
  `req_server_push_data_end` int DEFAULT '0' COMMENT '服务器推送数据结束',
  `in_game` int DEFAULT '0' COMMENT '进入游戏',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channelid_datastr` (`channel_id`,`date_str`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='登录打点数据统计';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `dot_data_task_statistic`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `dot_data_task_statistic` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器ID',
  `task_id` int DEFAULT '0' COMMENT '任务ID',
  `task_name` varchar(255) DEFAULT '' COMMENT '任务名称',
  `start_num` int DEFAULT '0' COMMENT '接取人数',
  `finish_num` int DEFAULT '0' COMMENT '完成人数',
  PRIMARY KEY (`id`),
  KEY `channel_id` (`channel_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='任务打点数据统计';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `fix_code`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `fix_code` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `server_uids` varchar(255) DEFAULT '' COMMENT '热更的服务器唯一ID集合',
  `file_names` text COMMENT '配置文件相对路径',
  `user_id` bigint DEFAULT '0' COMMENT '操作员ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作员名称',
  `fix_time` varchar(255) DEFAULT '' COMMENT '热更时间批号',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='热更代码记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `fix_code_result`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `fix_code_result` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `fix_id` bigint DEFAULT '0' COMMENT '修正记录ID',
  `server_uid` int DEFAULT '0' COMMENT '服务器唯一ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `status` int DEFAULT '0' COMMENT '处理状态，0未处理，1成功，2失败',
  `code` int DEFAULT '0' COMMENT '服务器响应码',
  `message` varchar(255) DEFAULT '' COMMENT '服务器响应消息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='热更代码结果记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `fix_design`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `fix_design` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `server_uids` varchar(255) DEFAULT '' COMMENT '热更的服务器唯一ID集合',
  `file_names` text COMMENT '配置文件相对路径',
  `user_id` bigint DEFAULT '0' COMMENT '操作员ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作员名称',
  `fix_time` varchar(255) DEFAULT '' COMMENT '热更时间批号',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='热更配置记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `fix_design_result`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `fix_design_result` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `fix_id` bigint DEFAULT '0' COMMENT '修正记录ID',
  `server_uid` int DEFAULT '0' COMMENT '服务器唯一ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `status` int DEFAULT '0' COMMENT '处理状态，0未处理，1成功，2失败',
  `code` int DEFAULT '0' COMMENT '服务器响应码',
  `message` varchar(255) DEFAULT '' COMMENT '服务器响应消息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='热更配置结果记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `forbid_list`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `forbid_list` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '唯一ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `user_id` bigint DEFAULT '0' COMMENT '操作人ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作人名字',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channelid_openid` (`channel_id`,`open_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='封禁账号表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `fushun_setting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `fushun_setting` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '数据ID',
  `game_id` varchar(255) DEFAULT '' COMMENT '渠道参数游戏ID',
  `game_key` varchar(255) DEFAULT '' COMMENT '游戏密钥',
  `login_url` varchar(255) DEFAULT '' COMMENT '验证登录URL',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='福顺参数设置';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_cause`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_cause` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '事件ID',
  `name` varchar(255) DEFAULT '' COMMENT '事件名',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏流水事件表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_channel`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_channel` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '渠道ID',
  `name` varchar(255) DEFAULT '' COMMENT '渠道名字',
  `platform_id` bigint DEFAULT '0' COMMENT '归属平台ID',
  `platform_name` varchar(255) DEFAULT '' COMMENT '归属平台名称',
  `user_id` bigint DEFAULT '0' COMMENT '操作员ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作员名称',
  `bulletin_id` bigint DEFAULT '0' COMMENT '公告ID',
  `program_version` varchar(255) DEFAULT '' COMMENT '客户端程序版本号',
  `resource_version` varchar(255) DEFAULT '' COMMENT '客户端资源版本号',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏渠道表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_channel_server`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_channel_server` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '关系ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名字',
  `server_uid` int DEFAULT '0' COMMENT '服务器唯一ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `server_name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `region_id` int DEFAULT '0' COMMENT '所属大区ID',
  `region_name` varchar(255) DEFAULT '' COMMENT '所属大区名称',
  `user_id` bigint DEFAULT '0' COMMENT '操作员ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作员名称',
  `recommend` char(5) DEFAULT 'false' COMMENT '是否为推荐服务器',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channelid_serverid` (`channel_id`,`server_id`) USING BTREE,
  KEY `channelid` (`channel_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏渠道与服务器关系表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_db`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_db` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `db_name` varchar(255) NOT NULL COMMENT '数据库名字，唯一ID',
  `platform_id` int DEFAULT '0' COMMENT '平台ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `type` varchar(255) DEFAULT '' COMMENT '服务器类型',
  `zone_id` int DEFAULT '0' COMMENT '在服务器里面用的一个ID，基本是1',
  `alias` varchar(255) DEFAULT '' COMMENT '别名',
  `ip_port` varchar(255) DEFAULT '' COMMENT 'IP与端口，填内网IP与端口',
  `user` varchar(255) DEFAULT '' COMMENT '数据库用户',
  `password` varchar(255) DEFAULT '' COMMENT '数据库密码',
  `min_idle` int DEFAULT '0' COMMENT '最少空闲连接数',
  `max_active` int DEFAULT '0' COMMENT '最大活跃连接数',
  `max_wait_millis` int DEFAULT '0' COMMENT '最大等级时间',
  PRIMARY KEY (`db_name`),
  UNIQUE KEY `db_name` (`db_name`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏数据库管理表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_platform`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_platform` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '平台ID',
  `name` varchar(255) DEFAULT '' COMMENT '平台名称',
  `user_id` bigint DEFAULT '0' COMMENT '操作员ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作员名称',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏平台表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_region`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_region` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据唯一ID',
  `region_id` int DEFAULT '0' COMMENT '大区ID',
  `name` varchar(255) DEFAULT '' COMMENT '大区名称',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名字',
  `server_type` int DEFAULT '0' COMMENT '服务器类型，1测试服，2审核服，3正式服',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channelid_regionid` (`channel_id`,`region_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏大区表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_server`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_server` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL AUTO_INCREMENT COMMENT '数据唯一ID',
  `platform_id` bigint DEFAULT '0' COMMENT '归属平台ID',
  `platform_name` varchar(255) DEFAULT '' COMMENT '归属平台名称',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `server_type` int DEFAULT '0' COMMENT '服务器类型，1测试服，2审核服，3正式服',
  `socket_type` varchar(255) DEFAULT '' COMMENT 'socket连接方式',
  `external_ip` varchar(255) DEFAULT '' COMMENT '外网IP',
  `internal_ip` varchar(255) DEFAULT '' COMMENT '内网IP',
  `tcp_port` int DEFAULT '0' COMMENT 'tcp/ws端口',
  `http_port` int DEFAULT '0' COMMENT 'http端口',
  `db_game_name` varchar(255) DEFAULT '' COMMENT '游戏数据库名',
  `db_log_name` varchar(255) DEFAULT '' COMMENT '日志数据库名',
  `status` int DEFAULT '0' COMMENT '状态，0维护，1流畅，2爆满，3新服',
  `recommend` char(5) DEFAULT 'false' COMMENT '是否为推荐服务器',
  `open_time` datetime DEFAULT NULL COMMENT '预期开服时间',
  `real_open_time` datetime DEFAULT NULL COMMENT '实际开服时间',
  `send_open_status` int DEFAULT '0' COMMENT '开服时间是否发送成功，0未发送，1成功，2失败',
  `maintain` char(5) DEFAULT 'false' COMMENT '服务器是否维护中',
  `maintain_response` char(5) DEFAULT 'false' COMMENT '服务器维护消息是否发送成功',
  `merge` char(5) DEFAULT 'false' COMMENT '服务器是否已被合服',
  `hide` char(5) DEFAULT 'false' COMMENT '是否隐藏入口',
  PRIMARY KEY (`id`),
  UNIQUE KEY `platformid_serverid` (`platform_id`,`server_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏服务器表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `game_server_runtime`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `game_server_runtime` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `server_uid` int NOT NULL COMMENT '服务器唯一ID',
  `register_num` int DEFAULT '0' COMMENT '注册数',
  `create_num` int DEFAULT '0' COMMENT '创角数',
  `online_num` int DEFAULT '0' COMMENT '在线数',
  `battle_num` int DEFAULT '0' COMMENT '战斗数',
  `curr_battle_num` int DEFAULT '0' COMMENT '当前战斗数',
  `running` char(5) DEFAULT 'false' COMMENT '服务器是否正常运行',
  `heart_time` datetime DEFAULT NULL COMMENT '最后心跳时间',
  `max_memory` varchar(255) DEFAULT '' COMMENT '最大可用内存',
  `free_memory` varchar(255) DEFAULT '' COMMENT '空闲内存',
  `total_memory` varchar(255) DEFAULT '' COMMENT '占用内存（占用内存=空闲内存+实际使用内存）',
  `used_memory` varchar(255) DEFAULT '' COMMENT '实际使用内存',
  `left_memory` varchar(255) DEFAULT '' COMMENT '剩余可用内存（剩余可用内存=最大可用内存-实际使用内存）',
  PRIMARY KEY (`server_uid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='游戏服务器运行数据表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `gift_code`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gift_code` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `code` varchar(255) DEFAULT '' COMMENT '礼包码',
  `channel_id` bigint DEFAULT '0' COMMENT '所属渠道ID',
  `type` int DEFAULT '0' COMMENT '礼包码类型，1通码，2独享码',
  `config_id` int DEFAULT '0' COMMENT '配置礼包ID',
  `config_name` varchar(255) DEFAULT '' COMMENT '配置礼包名称',
  `user_id` bigint DEFAULT '0' COMMENT '创建的用户ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '创建的用户名称',
  `player_id` bigint DEFAULT '0' COMMENT '使用码的玩家ID',
  `player_name` varchar(255) DEFAULT '' COMMENT '使用码的玩家名称',
  PRIMARY KEY (`id`),
  UNIQUE KEY `code` (`code`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='礼包码表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `gift_code_cfg`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gift_code_cfg` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL COMMENT '礼包ID',
  `name` varchar(255) DEFAULT '' COMMENT '礼包名字',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='兑换码礼包配置';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `gift_code_share_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gift_code_share_log` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `code` varchar(255) DEFAULT '' COMMENT '礼包码',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `player_name` varchar(255) DEFAULT '' COMMENT '玩家名称',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='共享礼包码使用情况表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `god_finger`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `god_finger` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名字',
  `server_uid` int DEFAULT '0' COMMENT '服务器唯一ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `server_name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账号ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家昵称',
  `remark` varchar(255) DEFAULT '' COMMENT '备注',
  `money` bigint DEFAULT '0' COMMENT '每日金额',
  `user_id` bigint DEFAULT '0' COMMENT '添加金手指的用户',
  `user_name` varchar(255) DEFAULT '' COMMENT '添加金手指的用户',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='金手指表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `item_cfg`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `item_cfg` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL COMMENT '道具ID',
  `name` varchar(255) DEFAULT '' COMMENT '道具名',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='道具配置';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_setting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_setting` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT 'ID',
  `protocol` varchar(255) DEFAULT '' COMMENT '邮件协议',
  `host` varchar(255) DEFAULT '' COMMENT '邮箱系统服务器地址',
  `port` int DEFAULT '0' COMMENT '端口',
  `account` varchar(255) DEFAULT '' COMMENT '发件人邮箱地址',
  `auth_code` varchar(255) DEFAULT '' COMMENT '发件人邮箱授权码',
  `client_master_mail` varchar(255) DEFAULT '' COMMENT '客户端管理员邮箱地址',
  `server_master_mail` varchar(255) DEFAULT '' COMMENT '服务端管理员邮箱地址',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台邮箱发送配置';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `user_id` bigint DEFAULT '0' COMMENT '创建邮件的用户',
  `user_name` varchar(255) DEFAULT '' COMMENT '创建邮件的用户',
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `content` text COMMENT '内容',
  `rewards` varchar(5000) DEFAULT '' COMMENT '奖励',
  `type` int DEFAULT '0' COMMENT '邮件类型，1全服邮件，2玩家邮件',
  `server_uids` text COMMENT '服务器唯一ID集合',
  `send_server_uids` text COMMENT '已发送的服务器唯一ID集合',
  `delete_server_uids` text COMMENT '已发送删除的服务器唯一ID集合',
  `pids` text COMMENT '玩家ID集合，分号分隔',
  `player_level` int DEFAULT '0' COMMENT '收到邮件的玩家等级限制',
  `status` int DEFAULT '0' COMMENT '邮件审核状态，0未审核，1审核通过，2审核不通过，3通知删除',
  `check_user_id` bigint DEFAULT '0' COMMENT '审核用户ID',
  `check_user_name` varchar(255) DEFAULT '' COMMENT '审核用户',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统邮件表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `mail_system_result`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mail_system_result` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `mail_id` bigint DEFAULT '0' COMMENT '系统邮件ID',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器ID',
  `server_id` int DEFAULT '0' COMMENT '服务器名字',
  `server_name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `type_text` varchar(255) DEFAULT '' COMMENT '结果类型',
  `status` int DEFAULT '0' COMMENT '处理状态，0未处理，1成功，2失败',
  `message` varchar(255) DEFAULT '' COMMENT '处理信息',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统邮件发送回执表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `menu1_system`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `menu1_system` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `title` varchar(255) DEFAULT '' COMMENT '系统名字',
  `sort` bigint DEFAULT '0' COMMENT '排序位置',
  `icon` varchar(255) DEFAULT '' COMMENT '图标',
  `route_name` varchar(255) DEFAULT '' COMMENT '路由名字',
  `route_path` varchar(255) DEFAULT '' COMMENT '路由路径',
  `component` varchar(255) DEFAULT '' COMMENT '组件',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统菜单，系统菜单>模块菜单>功能菜单';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `menu2_module`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `menu2_module` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `system_id` bigint DEFAULT '0' COMMENT '所属的系统菜单ID',
  `title` varchar(255) DEFAULT '' COMMENT '模块名字',
  `sort` bigint DEFAULT '0' COMMENT '排序位置',
  `icon` varchar(255) DEFAULT '' COMMENT '图标',
  `route_name` varchar(255) DEFAULT '' COMMENT '路由名字',
  `route_path` varchar(255) DEFAULT '' COMMENT '路由路径',
  `component` varchar(255) DEFAULT '' COMMENT '组件',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='模块菜单，导航区的分类菜单';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `menu3_function`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `menu3_function` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `module_id` bigint DEFAULT '0' COMMENT '所属的模块菜单ID',
  `title` varchar(255) DEFAULT '' COMMENT '功能名字',
  `sort` bigint DEFAULT '0' COMMENT '排序位置',
  `icon` varchar(255) DEFAULT '' COMMENT '图标',
  `route_name` varchar(255) DEFAULT '' COMMENT '路由名字',
  `route_path` varchar(255) DEFAULT '' COMMENT '路由路径',
  `auth_clazz` varchar(255) DEFAULT '' COMMENT '权限验证归属类',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='功能菜单，具体的业务功能菜单';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '玩家ID，全平台唯一',
  `platform_id` bigint DEFAULT '0' COMMENT '平台ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `nick` varchar(255) DEFAULT '' COMMENT '昵称',
  `head` varchar(255) DEFAULT '' COMMENT '头像',
  `sex` int DEFAULT '0' COMMENT '性别，0无性别，1男，2女',
  `level` int DEFAULT '0' COMMENT '等级',
  `gold` bigint DEFAULT '0' COMMENT '金币',
  `diamond` bigint DEFAULT '0' COMMENT '钻石',
  `fighting` bigint DEFAULT '0' COMMENT '战力',
  `recharge` bigint DEFAULT '0' COMMENT '充值金额',
  `online` char(5) DEFAULT 'false' COMMENT '是否在线',
  `daily_online` bigint DEFAULT '0' COMMENT '今日在线时长',
  `born_time` datetime DEFAULT NULL COMMENT '创号时间',
  `last_login_time` datetime DEFAULT NULL COMMENT '最后登录时间',
  PRIMARY KEY (`id`),
  KEY `channelid_openid` (`channel_id`,`open_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_ltv`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_ltv` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器唯一ID',
  `born` varchar(255) DEFAULT '' COMMENT '创号日期，yyyyMMdd',
  `day_count` int DEFAULT '0' COMMENT '距离创号时间的天数',
  `money` bigint DEFAULT '0' COMMENT '总支付金额，单位分',
  `player_count` int DEFAULT '0' COMMENT '创号玩家数量',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channelid_born_daycount` (`channel_id`,`born`,`day_count`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家生命周期价值LTV表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_pay_remain`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_pay_remain` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器唯一ID',
  `born` varchar(255) DEFAULT '' COMMENT '创号日期，yyyyMMdd',
  `day_count` int DEFAULT '0' COMMENT '距离创号时间的天数',
  `player` int DEFAULT '0' COMMENT '人数',
  PRIMARY KEY (`id`),
  UNIQUE KEY `csbd` (`channel_id`,`server_uid`,`born`,`day_count`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家付费留存表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `player_remain`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `player_remain` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器唯一ID',
  `born` varchar(255) DEFAULT '' COMMENT '创号日期，yyyyMMdd',
  `day_count` int DEFAULT '0' COMMENT '距离创号时间的天数',
  `player` int DEFAULT '0' COMMENT '人数',
  PRIMARY KEY (`id`),
  UNIQUE KEY `csbd` (`channel_id`,`server_uid`,`born`,`day_count`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家留存表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_callback`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_callback` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `platform_id` bigint DEFAULT '0' COMMENT '平台ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家名字',
  `open_id` varchar(255) DEFAULT '' COMMENT '账号ID',
  `level` int DEFAULT '0' COMMENT '下单等级',
  `sdk_order_id` varchar(255) DEFAULT '' COMMENT '渠道订单ID',
  `game_order_id` varchar(255) DEFAULT '' COMMENT '游戏服的订单ID',
  `money` bigint DEFAULT '0' COMMENT '支付金额',
  `product_id` int DEFAULT '0' COMMENT '充值商品ID',
  `product_name` varchar(255) DEFAULT '' COMMENT '充值商品名字',
  `give` int DEFAULT '0' COMMENT '发货状态，0未处理，1发货成功，2发货失败',
  `remark` varchar(3000) DEFAULT '' COMMENT '备注',
  `remark_idx` int DEFAULT '0' COMMENT '备注序号',
  `test` int DEFAULT '0' COMMENT '是否测试订单，1是，0不是',
  `all_check` char(5) DEFAULT 'false' COMMENT '是否所有验证都通过',
  `sign` varchar(255) DEFAULT '' COMMENT '订单签名',
  `local_sign` varchar(255) DEFAULT '' COMMENT '本地订单签名',
  `extra_sign` varchar(255) DEFAULT '' COMMENT '扩展参数签名',
  `local_extra_sign` varchar(255) DEFAULT '' COMMENT '本地扩展参数签名',
  `remote_ip` varchar(255) DEFAULT '' COMMENT '请求的IP',
  `callback_data` text COMMENT '回调原数据',
  `game_response` varchar(255) DEFAULT '' COMMENT '游戏服的响应',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='充值回调表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_one_date`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_one_date` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名称',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器唯一ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `server_name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家昵称',
  `date_str` varchar(255) DEFAULT '' COMMENT '日期yyyyMMdd',
  `total_pay` bigint DEFAULT '0' COMMENT '当日总支付',
  `last_recharge_time` datetime DEFAULT NULL COMMENT '当日最后充值时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channel_player_date` (`channel_id`,`player_id`,`date_str`) USING BTREE,
  KEY `channelid` (`channel_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家某一天的充值表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_product_cfg`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_product_cfg` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` int NOT NULL COMMENT '商品ID',
  `name` varchar(255) DEFAULT '' COMMENT '商品名',
  `describe` varchar(255) DEFAULT '' COMMENT '商品描述',
  `money` bigint DEFAULT '0' COMMENT '金额，单位分',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品配置';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_product_count`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_product_count` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `product_id` int DEFAULT '0' COMMENT '商品ID',
  `product_name` varchar(255) DEFAULT '' COMMENT '商品名字',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `pay_money` bigint DEFAULT '0' COMMENT '支付金额',
  `callback_id` bigint DEFAULT '0' COMMENT '回调ID',
  `server_uid` int DEFAULT '0' COMMENT '服务器唯一ID',
  PRIMARY KEY (`id`),
  KEY `channelid` (`channel_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='充值商品统计表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_today`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_today` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `money` bigint DEFAULT '0' COMMENT '支付金额',
  `product_id` int DEFAULT '0' COMMENT '充值商品ID',
  `product_name` varchar(255) DEFAULT '' COMMENT '充值商品名字',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='今日充值表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `recharge_virtual`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `recharge_virtual` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '数据ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `server_uid` bigint DEFAULT '0' COMMENT '服务器唯一ID',
  `server_id` int DEFAULT '0' COMMENT '服务器ID',
  `server_name` varchar(255) DEFAULT '' COMMENT '服务器名字',
  `player_id` bigint DEFAULT '0' COMMENT '玩家ID',
  `nick` varchar(255) DEFAULT '' COMMENT '玩家名字',
  `open_id` varchar(255) DEFAULT '' COMMENT '账号ID',
  `product_id` int DEFAULT '0' COMMENT '充值商品ID',
  `product_name` varchar(255) DEFAULT '' COMMENT '充值商品名字',
  `money` bigint DEFAULT '0' COMMENT '金额',
  `user_id` bigint DEFAULT '0' COMMENT '操作员ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作员名称',
  `status` int DEFAULT '0' COMMENT '充值状态，0未处理，1成功，2失败',
  `remark` varchar(255) DEFAULT '' COMMENT '备注',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='虚拟充值（内部充值）表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `system_counter`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_counter` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '数据ID',
  `remain_time` bigint DEFAULT '0' COMMENT '留存统计时间',
  `pay_remain_time` bigint DEFAULT '0' COMMENT '付费留存统计时间',
  `ltv_time` bigint DEFAULT '0' COMMENT 'LTV统计时间',
  `god_finger_time` bigint DEFAULT '0' COMMENT '金手指发放时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统数据统计时间表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `name` varchar(255) DEFAULT '' COMMENT '用户名',
  `password` varchar(255) DEFAULT '' COMMENT '密码',
  `level` int DEFAULT '0' COMMENT '用户级别，高级别用户创建低级别用户，数字越小级别越高',
  `super_user` char(5) DEFAULT 'false' COMMENT '是否超级管理员，0不是，1是',
  `up_user_id` bigint DEFAULT '0' COMMENT '上级用户ID',
  `phone` varchar(255) DEFAULT '' COMMENT '手机号码',
  `mail_address` varchar(255) DEFAULT '' COMMENT '邮箱地址',
  `usable` char(5) DEFAULT 'false' COMMENT '是否可用',
  `can_read_sensitive` char(5) DEFAULT 'false' COMMENT '是否可查看敏感信息',
  PRIMARY KEY (`id`),
  UNIQUE KEY `name_index` (`name`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `user_channel`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_channel` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `user_id` bigint DEFAULT '0' COMMENT '用户ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '用户名称',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名称',
  `grant_user_id` bigint DEFAULT '0' COMMENT '授权的用户ID',
  `grant_user_name` varchar(255) DEFAULT '' COMMENT '授权的用户名称',
  PRIMARY KEY (`id`),
  UNIQUE KEY `userId_channelId` (`user_id`,`channel_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户渠道表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `user_function`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_function` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `user_id` bigint DEFAULT '0' COMMENT '用户ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '用户名称',
  `function_id` bigint DEFAULT '0' COMMENT '功能菜单ID',
  `function_name` varchar(255) DEFAULT '' COMMENT '功能菜单名字',
  `writee` char(5) DEFAULT 'false' COMMENT '是否具有写权限',
  `grant_user_id` bigint DEFAULT '0' COMMENT '授权的用户ID',
  `grant_user_name` varchar(255) DEFAULT '' COMMENT '授权的用户名称',
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_uf` (`user_id`,`function_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户功能权限表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `wabo_setting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wabo_setting` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '数据ID',
  `game_id` varchar(255) DEFAULT '' COMMENT '渠道参数游戏ID',
  `game_key` varchar(255) DEFAULT '' COMMENT '游戏密钥',
  `login_url` varchar(255) DEFAULT '' COMMENT '验证登录URL',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='wabo渠道参数设置';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `white_list`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `white_list` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '唯一ID',
  `channel_id` bigint DEFAULT '0' COMMENT '渠道ID',
  `channel_name` varchar(255) DEFAULT '' COMMENT '渠道名字',
  `open_id` varchar(255) DEFAULT '' COMMENT '账户ID',
  `user_id` bigint DEFAULT '0' COMMENT '操作人ID',
  `user_name` varchar(255) DEFAULT '' COMMENT '操作人名字',
  `remark` varchar(255) DEFAULT '' COMMENT '备注',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channelid_openid` (`channel_id`,`open_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='白名单表';
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `yile_setting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `yile_setting` (
  `insert_time` datetime DEFAULT NULL COMMENT '插入时间',
  `update_time` datetime DEFAULT NULL COMMENT '更新时间',
  `id` bigint NOT NULL COMMENT '数据ID',
  `platform_id` bigint DEFAULT '0' COMMENT '益乐平台数据ID',
  `game_id` varchar(255) DEFAULT '' COMMENT '益乐平台数据ID',
  `product_key` varchar(255) DEFAULT '' COMMENT '益乐平台数据ID',
  `charge_key` varchar(255) DEFAULT '' COMMENT '益乐平台数据ID',
  `login_url` varchar(255) DEFAULT '' COMMENT '益乐平台数据ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='益乐渠道参数设置';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;


CREATE TABLE IF NOT EXISTS `account` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `username` varchar(64) NOT NULL,
  `password_hash` varchar(128) NOT NULL,
  `open_id` varchar(128) NOT NULL,
  `created_at` datetime DEFAULT NULL,
  `last_login_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account_username` (`username`),
  UNIQUE KEY `uk_account_open_id` (`open_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
