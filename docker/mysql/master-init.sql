-- Initialize master: create database, table and replication user

CREATE DATABASE IF NOT EXISTS panel__examplecom
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE panel__examplecom;

-- panel__examplecom.orders definition
CREATE TABLE IF NOT EXISTS orders (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) NOT NULL,
  `auto_id` int(11) NOT NULL,
  `page_id` varchar(1000) NOT NULL,
  `charge` decimal(21,7) DEFAULT NULL,
  `cost` decimal(21,7) DEFAULT NULL,
  `charge_currency` varchar(10) NOT NULL,
  `cost_currency` varchar(10) NOT NULL,
  `start_count` int(11) DEFAULT NULL,
  `count` int(11) NOT NULL,
  `overquantity` int(11) NOT NULL,
  `service` int(11) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4;

-- Replication user for the slave
CREATE USER 'replicator'@'%' IDENTIFIED BY 'replicator_password';
GRANT REPLICATION SLAVE ON *.* TO 'replicator'@'%';
FLUSH PRIVILEGES;

