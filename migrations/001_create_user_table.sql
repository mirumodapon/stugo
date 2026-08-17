-- +goose Up
CREATE TABLE `users` (
  `user_id` VARCHAR(20) NOT NULL,
  `email` VARCHAR(256) NOT NULL,
  `name` VARCHAR(50) NOT NULL,

  `birthday` DATE,
  `phone` VARCHAR(10),
  `address` VARCHAR(120),

  `gender` ENUM('MALE', 'FEMALE', 'OTHER', 'UNKNOWN') NOT NULL DEFAULT 'UNKNOWN',
  `graduated` BOOLEAN NOT NULL DEFAULT FALSE,
  `education` ENUM('BBE', 'CBE', 'PBE'),
  `grade` SMALLINT UNSIGNED,
  `type` ENUM('STUDENT', 'TEACHER', 'STAFF', 'ADMIN', 'SUPER') NOT NULL DEFAULT 'STUDENT',

  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  PRIMARY KEY(`user_id`),
  UNIQUE KEY `users_email_uq` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE IF EXISTS `users`;
