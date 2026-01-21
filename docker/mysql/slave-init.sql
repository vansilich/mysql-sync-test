-- Configure slave to replicate from master using GTID

CHANGE MASTER TO
  MASTER_HOST='mysql-master',
  MASTER_USER='replicator',
  MASTER_PASSWORD='replicator_password',
  MASTER_PORT=3306,
  MASTER_AUTO_POSITION=1;

START SLAVE;

