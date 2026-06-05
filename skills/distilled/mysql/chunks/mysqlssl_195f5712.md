# 场景: mysql增加ssl自动化

- 产品: mysql
- UUID: dfad54cf-3c46-4a0f-9dd4-e0249d8724d8
- 来源: mysql/mysql/data (12).json
- 能力: SSL、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → ModifyUDBInstanceSSL → PoweroffUHostInstance → RestartUDBInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证01

- create database if not exists test
## SQL: crud-登录实例-确保实例内部ssl和外部一致

- SELECT VARIABLE_NAME, VARIABLE_VALUE FROM performance_schema.global_variables WHERE VARIABLE_NAME IN ('have_openssl','have_ssl');
