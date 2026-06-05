# 场景: 定时_存转存升降级

- 产品: mysql
- UUID: 184f8304-1de6-42a5-a584-6a7befb9a398
- 来源: mysql/mysql/data.json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、定时任务、实例内 SQL 校验、实例创建链路

## API 流程

AddUDBScheduleTask → CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetResourceConfigInfo → ListUDBParamTemplate → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证01

- create database if not exists test
## SQL: CRUD验证02

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD验证03

- insert into users (name) values ('Alice')
## SQL: CRUD验证04

- select * from users
## SQL: CRUD验证05

- update users set name = 'Bob' where name = 'Alice'
## SQL: CRUD验证06

- delete from users where name = 'Bob'
## SQL: CRUD验证07

- show databases like 'test'
