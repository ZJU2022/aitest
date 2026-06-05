# 场景: 容灾03-磁盘cpu100%卡死

- 产品: mysql
- UUID: c293ae4d-ab59-4b26-83ed-9e2fa222efa5
- 来源: mysql/mysql/data (11).json
- 能力: 升降级/规格/磁盘、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetMetric → ListUDBParamTemplate → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证02-构造5G数据 - copy

- CREATE DATABASE IF NOT EXISTS test_bigdata
- USE test_bigdata
- CREATE TABLE IF NOT EXISTS big_table (id BIGINT AUTO_INCREMENT PRIMARY KEY, pad VARBINARY(8000)) ENGINE=InnoDB
- DROP PROCEDURE IF EXISTS insert_worker
- CREATE PROCEDURE insert_worker(IN rows_to_insert BIGINT) BEGIN DECLARE i BIGINT DEFAULT 0; SET @pad = REPEAT('a',8000); START TRANSACTION; WHILE i < rows_to_insert DO INSERT INTO big_table(pad) VALUES (@pad); SET i = i + 1; IF i % 10000 = 0 THEN COMMIT; START TRANSACTION; END IF; END WHILE; COMMIT; END
- CALL insert_worker(600000)
