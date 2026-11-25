/*M!999999\- enable the sandbox mode */ 
-- MariaDB dump 10.19  Distrib 10.11.14-MariaDB, for debian-linux-gnu (x86_64)
--
-- Host: localhost    Database: pakito
-- ------------------------------------------------------
-- Server version	10.11.14-MariaDB-0ubuntu0.24.04.1

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `notifications`
--

DROP TABLE IF EXISTS `notifications`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `notifications` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `type` enum('error','msg','friend','chat') NOT NULL,
  `text` varchar(255) NOT NULL,
  `user_id` int(11) NOT NULL,
  `new` tinyint(1) NOT NULL,
  `dest_chat_id` int(11) DEFAULT NULL,
  `dest_user_id` int(11) DEFAULT NULL,
  `time` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `dest_chat_id` (`dest_chat_id`),
  KEY `dest_user_id` (`dest_user_id`),
  CONSTRAINT `notifications_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
  CONSTRAINT `notifications_ibfk_2` FOREIGN KEY (`dest_chat_id`) REFERENCES `chats` (`id`),
  CONSTRAINT `notifications_ibfk_3` FOREIGN KEY (`dest_user_id`) REFERENCES `users` (`id`),
  /* Enforces the polymorphic association at the DB level:
    `type` determines which destination column must be set. */
  CONSTRAINT `check_constraint` CHECK
      (`type` = 'friend' and `dest_chat_id` is null and `dest_user_id` is not null 
    or
      `type` = 'chat' and `dest_chat_id` is not null and `dest_user_id` is null 
    or
      (`type` = 'error' or `type` = 'msg') and `dest_chat_id` is null and `dest_user_id` is null)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;


--
-- Table structure for table `chat_user`
--

DROP TABLE IF EXISTS `chat_user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `chat_user` (
  `chat` int(11) NOT NULL,
  `user` int(11) NOT NULL,
  UNIQUE KEY `chat` (`chat`,`user`),
  KEY `user` (`user`),
  CONSTRAINT `chat_user_ibfk_1` FOREIGN KEY (`chat`) REFERENCES `chats` (`id`),
  CONSTRAINT `chat_user_ibfk_2` FOREIGN KEY (`user`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `chat_user`
--

LOCK TABLES `chat_user` WRITE;
/*!40000 ALTER TABLE `chat_user` DISABLE KEYS */;
INSERT INTO `chat_user` VALUES
(2,1),
(2,3),
(2,15);
/*!40000 ALTER TABLE `chat_user` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `chats`
--

DROP TABLE IF EXISTS `chats`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `chats` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(25) NOT NULL,
  `owner` int(11) NOT NULL,
  `private_chat_users` varchar(20) UNIQUE,
  PRIMARY KEY (`id`),
  KEY `owner` (`owner`),
  CONSTRAINT `chats_ibfk_1` FOREIGN KEY (`owner`) REFERENCES `users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `chats`
--

LOCK TABLES `chats` WRITE;
/*!40000 ALTER TABLE `chats` DISABLE KEYS */;
INSERT INTO `chats` VALUES
(2,'chat chulisimo',1, NULL);
/*!40000 ALTER TABLE `chats` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Temporary table structure for view `chat_view`
--

DROP TABLE IF EXISTS `chat_view`;
/*!50001 DROP VIEW IF EXISTS `chat_view`*/;
SET @saved_cs_client     = @@character_set_client;
SET character_set_client = utf8mb4;
/*!50001 CREATE VIEW `chat_view` AS SELECT
 1 AS `name`,
  1 AS `username`,
  1 AS `msg`,
  1 AS `time` */;
SET character_set_client = @saved_cs_client;

--
-- Table structure for table `messages`
--

DROP TABLE IF EXISTS `messages`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `messages` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `sender_id` int(11) NOT NULL,
  `chat_id` int(11) NOT NULL,
  `msg` varchar(255) NOT NULL,
  `time` timestamp NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `sender_id` (`sender_id`),
  KEY `chat_id` (`chat_id`),
  CONSTRAINT `messages_ibfk_1` FOREIGN KEY (`sender_id`) REFERENCES `users` (`id`),
  CONSTRAINT `messages_ibfk_2` FOREIGN KEY (`chat_id`) REFERENCES `chats` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `messages`
--

LOCK TABLES `messages` WRITE;
/*!40000 ALTER TABLE `messages` DISABLE KEYS */;
INSERT INTO `messages` VALUES
(1,1,2,'QUE PASA GRUPO','2026-09-26 18:05:14'),
(2,1,2,'Es que nadie más habla??','2026-09-26 18:37:49'),
(3,3,2,'Ay hola peperoni','2026-09-26 18:38:04'),
(4,15,2,'Hola pepito','2026-09-26 18:38:51');
/*!40000 ALTER TABLE `messages` ENABLE KEYS */;
UNLOCK TABLES;
/*!50003 SET @saved_cs_client      = @@character_set_client */ ;
/*!50003 SET @saved_cs_results     = @@character_set_results */ ;
/*!50003 SET @saved_col_connection = @@collation_connection */ ;
/*!50003 SET character_set_client  = utf8mb3 */ ;
/*!50003 SET character_set_results = utf8mb3 */ ;
/*!50003 SET collation_connection  = utf8mb3_general_ci */ ;
/*!50003 SET @saved_sql_mode       = @@sql_mode */ ;
/*!50003 SET sql_mode              = 'STRICT_TRANS_TABLES,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION' */ ;
DELIMITER ;;
/*!50003 CREATE*/ /*!50017 DEFINER=`pong_user`@`localhost`*/ /*!50003 TRIGGER check_if_sender_in_chat BEFORE INSERT ON messages FOR EACH ROW BEGIN
IF NOT EXISTS ( SELECT 1 FROM chat_user WHERE chat = NEW.chat_id AND user = NEW.sender_id ) THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = "Error: Sender not in chat"; END IF; END */;;
DELIMITER ;
/*!50003 SET sql_mode              = @saved_sql_mode */ ;
/*!50003 SET character_set_client  = @saved_cs_client */ ;
/*!50003 SET character_set_results = @saved_cs_results */ ;
/*!50003 SET collation_connection  = @saved_col_connection */ ;

--
-- Temporary table structure for view `user_chat_view`
--

DROP TABLE IF EXISTS `user_chat_view`;
/*!50001 DROP VIEW IF EXISTS `user_chat_view`*/;
SET @saved_cs_client     = @@character_set_client;
SET character_set_client = utf8mb4;
/*!50001 CREATE VIEW `user_chat_view` AS SELECT
 1 AS `chat_id`,
  1 AS `name`,
  1 AS `user`,
  1 AS `username`,
  1 AS `alias` */;
SET character_set_client = @saved_cs_client;

--
-- Table structure for table `users`
--

DROP TABLE IF EXISTS `users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `users` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `username` varchar(20) NOT NULL,
  `alias` varchar(255) DEFAULT NULL,
  `avatar` varchar(64) DEFAULT NULL,
  `password_hash` VARCHAR(255),
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`)
) ENGINE=InnoDB AUTO_INCREMENT=23 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `users`
--

LOCK TABLES `users` WRITE;
/*!40000 ALTER TABLE `users` DISABLE KEYS */;
INSERT INTO `users` (`id`, `username`, `alias`, `password_hash`) VALUES
(1,'pepe','pepito', '$2a$10$d.133hv4dZAuDIDgDBiSVe6JcKfrgiKZzCacT.9vilzn8fWbYtgPm'),
(3,'pepa','pepa pepita', '$2a$10$JxekNi7LySZr7.gXVkXTA.SDK7u/lHC7IYqk/kZN4cpsG8TWLtS3W'),
(5,'pepa2','pepa pepita', '$2a$10$PG75kQuiOh7YasRQCcoxZOaB5EL4WUDFNLY0zvBF3a6hHRiqBiNQe'),
(12,'pepa3','pepa pepita', '$2a$10$y.Xxgtyoyh3n/Svc3PUiBe/f5SIPWs0wr2rCup19hDJBOUrG8.bka'),
(13,'pepa4','pepa pepita', '$2a$10$KXud9B8F89h3YFb40hzA7.MA.xLq9Z6tzuGE17LHblbYAtR9ed8TO'),
(15,'pepa5','pepa pepita', '$2a$10$pp/KmBz.T6FWL2rqdztur.s665DDQaTu4lkh8nxtvsdeQVFUnCF0O');
/*!40000 ALTER TABLE `users` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Final view structure for view `chat_view`
--

CREATE TABLE `sessions` (
  `id` bigint(20) unsigned NOT NULL,
  `user_id` int(11) NOT NULL,
  `expires_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  CONSTRAINT `sessions_user_fk` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

/*!50001 DROP VIEW IF EXISTS `chat_view`*/;
/*!50001 SET @saved_cs_client          = @@character_set_client */;
/*!50001 SET @saved_cs_results         = @@character_set_results */;
/*!50001 SET @saved_col_connection     = @@collation_connection */;
/*!50001 SET character_set_client      = utf8mb3 */;
/*!50001 SET character_set_results     = utf8mb3 */;
/*!50001 SET collation_connection      = utf8mb3_general_ci */;
/*!50001 CREATE ALGORITHM=UNDEFINED */
/*!50013 DEFINER=`pong_user`@`localhost` SQL SECURITY DEFINER */
/*!50001 VIEW `chat_view` AS select `chat_id`,`u`.`username` AS `username`,`m`.`msg` AS `msg`,`m`.`time` AS `time` from ((`messages` `m` join `chats` `c` on(`c`.`id` = `m`.`chat_id`)) join `users` `u` on(`u`.`id` = `m`.`sender_id`)) */;
/*!50001 SET character_set_client      = @saved_cs_client */;
/*!50001 SET character_set_results     = @saved_cs_results */;
/*!50001 SET collation_connection      = @saved_col_connection */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

--
-- Final view structure for view `user_chat_view`
--

/*!50001 DROP VIEW IF EXISTS `user_chat_view`*/;
/*!50001 SET @saved_cs_client          = @@character_set_client */;
/*!50001 SET @saved_cs_results         = @@character_set_results */;
/*!50001 SET @saved_col_connection     = @@collation_connection */;
/*!50001 SET character_set_client      = utf8mb3 */;
/*!50001 SET character_set_results     = utf8mb3 */;
/*!50001 SET collation_connection      = utf8mb3_general_ci */;
/*!50001 CREATE ALGORITHM=UNDEFINED */
/*!50013 DEFINER=`pong_user`@`localhost` SQL SECURITY DEFINER */
/*!50001 VIEW `user_chat_view` AS select `cu`.`chat` AS `chat_id`,`c`.`name` AS `name`,`cu`.`user` AS `user`,`u`.`username` AS `username`,`u`.`alias` AS `alias` from ((`chat_user` `cu` join `chats` `c` on(`cu`.`chat` = `c`.`id`)) join `users` `u` on(`cu`.`user` = `u`.`id`)) */;
/*!50001 SET character_set_client      = @saved_cs_client */;
/*!50001 SET character_set_results     = @saved_cs_results */;
/*!50001 SET collation_connection      = @saved_col_connection */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;


/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-09-29 12:17:31
