# 场景: 跨地域备份巡检-new

- 产品: mysql
- UUID: 4a873ec9-4a4d-45d5-8650-64a1ee137c33
- 来源: mysql/mysql/data (16).json
- 能力: 备份/恢复、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

BackupUDBInstance → CreateUDBInstance → CreateUDBInstanceByCrossBackup → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstance → DescribeUDBInstanceBackupState → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBInstanceCrossBackup → ListUDBParamTemplate → ModifyUDBCrossBackupStrategy → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD～创造large表

- CREATE DATABASE IF NOT EXISTS test;
- USE test;
- CREATE TABLE large_data_table (id INT AUTO_INCREMENT PRIMARY KEY,data TEXT);
- INSERT INTO large_data_table (data) SELECT REPEAT('A', 10000) FROM (SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9 UNION ALL SELECT 10) t1, (SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9 UNION ALL SELECT 10) t2;
