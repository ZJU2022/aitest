# 场景: udbproxy综合测试-绑定多节点

- 产品: mysql
- UUID: f6fd5df2-9fd2-4c24-87ad-11ee6c8c0dd1
- 来源: mysql/mysql/data (8).json
- 能力: 升降级/规格/磁盘、从库/HA、数据库代理、资源回收、参数模板、实例创建链路

## API 流程

AddUDBProxyFlowCtrlRule → AddUDBProxyNode → AddUDBProxyReplicaDB → AddUDBProxySQLRouter → BindAlertStrategy → CreateUDBInstance → CreateUDBProxy → CreateUDBSlave → CreateUHostInstance → DeleteUDBInstance → DeleteUDBProxy → DeleteUDBProxyFlowCtrlRule → DeleteUDBProxyNode → DeleteUDBProxySQLRouter → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUDBProxy → DescribeUHostInstance → DescribeVPC → DisableUDBProxyFlowCtrlRule → DisableUDBProxySQLRouter → EnableUDBProxyFlowCtrlRule → EnableUDBProxySQLRouter → ListAlertStrategy → ListUDBParamTemplate → ListUDBProxyInstanceByDB → ModifyUDBProxyAttribute → ModifyUDBProxyFlowCtrlRule → ModifyUDBProxyParam → ModifyUDBProxyReadWeight → ModifyUDBProxySQLRouter → PoweroffUHostInstance → RemoveUDBProxyReplicaDB → ResizeUDBProxy → RestartUDBProxy → StartUDBProxy → StopUDBInstance → StopUDBProxy → TerminateUHostInstance → UnBindAlertStrategy

