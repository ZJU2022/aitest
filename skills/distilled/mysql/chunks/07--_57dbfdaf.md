# 场景: 只读从库场景覆盖07-跨可用区-拨测

- 产品: mysql
- UUID: 99ae1dca-5f80-4087-9d77-995944f5a7ad
- 来源: mysql/mysql/data (2).json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、参数模板、实例内 SQL 校验、跨可用区、实例创建链路

## API 流程

CreateUDBInstance → CreateUDBSlave → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → PromoteUDBSlave → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证01

- create database if not exists test
## SQL: CRUD验证02

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: 构造高可用异常

- reset master;
## SQL: CRUD验证03

- insert into users (name) values ('Alice')
## SQL: CRUD验证01

- create database if not exists test
## SQL: CRUD验证02

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD验证03

- insert into users (name) values ('Bob')
## SQL: CRUD验证04

- select * from users
## SQL: CRUD验证05

- update users set name = 'Cob' where name = 'Bob'
## SQL: CRUD验证06

- delete from users where name = 'Cob'
## SQL: CRUD验证07

- show databases like 'test'
