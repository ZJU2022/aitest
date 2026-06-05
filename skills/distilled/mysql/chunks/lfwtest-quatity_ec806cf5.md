# 场景: lfwtest-quatity测试

- 产品: mysql
- UUID: b5f59755-49b2-434e-8e15-219f37709ebe
- 来源: mysql/mysql/data (12).json
- 能力: 参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate

