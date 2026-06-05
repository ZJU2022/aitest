# 场景: udbproxy综合测试

- 产品: proxy
- UUID: c018980b-14b2-4840-b2a5-b62de2efa388
- 来源: proxy/proxy/data (8).json
- 能力: 升降级/规格/磁盘、从库/HA、数据库代理、资源回收、计费项、参数模板、实例创建链路

## API 流程

AddUDBProxyFlowCtrlRule → AddUDBProxyNode → AddUDBProxyReplicaDB → AddUDBProxySQLRouter → BindAlertStrategy → CreateUDBInstance → CreateUDBProxy → CreateUDBSlave → DeleteUDBInstance → DeleteUDBProxy → DeleteUDBProxyFlowCtrlRule → DeleteUDBProxyNode → DeleteUDBProxySQLRouter → DescribeUDBInstanceState → DescribeUDBProxy → DisableUDBProxyFlowCtrlRule → DisableUDBProxySQLRouter → EnableUDBProxyFlowCtrlRule → EnableUDBProxySQLRouter → GetResourceConfigInfo → ListAlertStrategy → ListUDBParamTemplate → ListUDBProxyInstanceByDB → ModifyUDBProxyAttribute → ModifyUDBProxyFlowCtrlRule → ModifyUDBProxyParam → ModifyUDBProxyReadWeight → ModifyUDBProxySQLRouter → RemoveUDBProxyReplicaDB → ResizeUDBProxy → RestartUDBProxy → StartUDBProxy → StopUDBInstance → StopUDBProxy → UnBindAlertStrategy

