# 场景: 磁盘热升级02～无memory引擎-拨测

- 产品: mysql
- UUID: ffa701a9-d8c0-4fb5-a4e0-4941b6df5ee0
- 来源: mysql/mysql/data (13).json
- 能力: 升降级/规格/磁盘、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证01～建库

- create database if not exists lfwtest
## SQL: CRUD验证02~建表

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD验证03～确认engine

- select TABLE_SCHEMA,TABLE_NAME,ENGINE from information_schema.tables where table_schema not in ('information_schema','performance_schema','mysql','test') and engine ='memory';
