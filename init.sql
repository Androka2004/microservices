CREATE DATABASE IF NOT EXISTS `order`;
CREATE DATABASE IF NOT EXISTS `payment`;
CREATE DATABASE IF NOT EXISTS `shipping`;

CREATE TABLE IF NOT EXISTS `order`.`products` (
  `id`           INT UNSIGNED    NOT NULL AUTO_INCREMENT,
  `product_code` VARCHAR(100)    NOT NULL,
  `name`         VARCHAR(255)    NOT NULL,
  `created_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_product_code` (`product_code`)
);

INSERT IGNORE INTO `order`.`products` (`product_code`, `name`) VALUES
  ('PROD-001', 'Teclado Mecânico'),
  ('PROD-002', 'Mouse Sem Fio'),
  ('PROD-003', 'Monitor 24"'),
  ('PROD-004', 'Headset Gamer'),
  ('PROD-005', 'Webcam HD');