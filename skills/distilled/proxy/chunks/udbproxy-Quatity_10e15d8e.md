# 场景: udbproxy综合测试-Quatity

- 产品: proxy
- UUID: eaef4964-3bc5-4c34-abe5-80a42b83cb6e
- 来源: proxy/proxy/data (8).json
- 能力: 升降级/规格/磁盘、从库/HA、数据库代理、资源回收、参数模板、实例创建链路

## API 流程

AddUDBProxyFlowCtrlRule → AddUDBProxyNode → AddUDBProxyReplicaDB → AddUDBProxySQLRouter → BindAlertStrategy → CreateUDBInstance → CreateUDBProxy → CreateUDBSlave → CreateUHostInstance → DeleteUDBInstance → DeleteUDBProxy → DeleteUDBProxyFlowCtrlRule → DeleteUDBProxyNode → DeleteUDBProxySQLRouter → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUDBProxy → DescribeUHostInstance → DescribeVPC → DisableUDBProxyFlowCtrlRule → DisableUDBProxySQLRouter → EnableUDBProxyFlowCtrlRule → EnableUDBProxySQLRouter → ListAlertStrategy → ListUDBParamTemplate → ListUDBProxyInstanceByDB → ModifyUDBProxyAttribute → ModifyUDBProxyFlowCtrlRule → ModifyUDBProxyParam → ModifyUDBProxyReadWeight → ModifyUDBProxySQLRouter → PoweroffUHostInstance → RemoveUDBProxyReplicaDB → ResizeUDBProxy → RestartUDBProxy → StartUDBProxy → StopUDBInstance → StopUDBProxy → TerminateUHostInstance → UnBindAlertStrategy

