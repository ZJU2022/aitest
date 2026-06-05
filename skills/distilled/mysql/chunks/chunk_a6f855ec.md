# 场景: 告警策略自动化

- 产品: mysql
- UUID: dd899b33-1dea-4e3e-b4bf-d82479d93782
- 来源: mysql/mysql/data (11).json
- 能力: 资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证01

- create database if not exists test
## SQL: CRUD验证02-建表

- CREATE TABLE bigdata (content LONGTEXT);
## SQL: CRUD验证03-构造数据

- INSERT INTO bigdata(content) SELECT REPEAT('x', 1024 * 1024) FROM information_schema.columns a, information_schema.columns b LIMIT 2000;
