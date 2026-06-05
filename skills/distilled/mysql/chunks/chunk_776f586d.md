# 场景: 自动扩容

- 产品: mysql
- UUID: 4e688de8-2a3f-4c11-bd4d-966b28349a7e
- 来源: mysql/mysql/data (12).json
- 能力: SSL、升降级/规格/磁盘、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetMetric → ListUDBParamTemplate → ModifyUDBInstanceName → ModifyUDBInstancePassword → ModifyUDBInstanceRemarkName → ModifyUDBInstanceSSL → PoweroffUHostInstance → ResizeUDBInstance → RestartUDBInstance → StartUDBInstance → StopUDBInstance → TerminateUHostInstance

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
