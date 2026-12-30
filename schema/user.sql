DROP TABLE IF EXISTS `user`;

CREATE TABLE `user` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `username` varchar(255) NOT NULL UNIQUE,
  `password` varchar(255) NOT NULL,
  `avatar` varchar(100) NOT NULL DEFAULT 'https://touhou.ir/icon.png',
  `permission` ENUM('unverified', 'verified', 'editor', 'admin') NOT NULL DEFAULT 'unverified',
  `favorite_character` varchar(50),
  `bio` varchar(1000) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=37 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;
