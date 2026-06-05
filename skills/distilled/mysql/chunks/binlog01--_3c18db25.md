# 场景: binlog转储01-回档至原实例-拨测

- 产品: mysql
- UUID: e263aa12-cc09-442b-b85e-c85b20540b2c
- 来源: mysql/mysql/data (14).json
- 能力: 备份/恢复、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

BackupUDBInstance → CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstance → DescribeUDBInstanceBackupState → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → ModifyUDBBinlogBackupStrategy → PoweroffUHostInstance → RollbackUDBInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证～切掉第一个binlog

- flush logs;
## SQL: CRUD验证01 - 建库

- create database if not exists test
## SQL: CRUD验证02 - 建表

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD验证03 - 插数据

- insert into users (name) values ('Alice')
## SQL: CRUD验证～获取权限01  

- update mysql.user set Super_priv='Y' where user='root';
- flush privileges;
## SQL: CRUD验证～命令使本地binlog不可用

- purge binary logs to 'mysql-bin.000002';
## SQL: CRUD验证～确认使用远端Binlog

- show binary logs;
## SQL: CRUD验证～确保有数据

- select * from users;
