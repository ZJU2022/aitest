# 场景: binlog转储03-具体库表回档至新实例-拨测

- 产品: mysql
- UUID: cbfd2f14-46ab-4c26-8faa-76cda675b065
- 来源: mysql/mysql/data (15).json
- 能力: 备份/恢复、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

BackupUDBInstance → CreateUDBInstance → CreateUDBInstanceByRecovery → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstance → DescribeUDBInstanceBackupState → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → ModifyUDBBinlogBackupStrategy → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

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
