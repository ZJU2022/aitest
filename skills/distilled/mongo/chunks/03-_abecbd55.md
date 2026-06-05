# 场景: 分片集全量回归测试03-新机型

- 产品: mongo
- UUID: 8559fb4f-b012-4153-baec-91d15969f2c7
- 来源: mongo/mongo/data (10).json
- 能力: 计费项、参数模板、实例创建链路

## API 流程

CreateUMongoDBConfigTemplate → CreateUMongoDBShardedCluster → DeleteUMongoDBConfigTemplate → DeleteUMongoDBShardedCluster → DescribeUMongoDBInstance → GetResourceConfigInfo → GetUMongoDBCfgTempItem → GetUMongoDBClusterConfig → ModifyUMongoDBCfgTempItem → ModifyUMongoDBClusterConfig → RestartUMongoDBCluster → StartUMongoDBCluster → StopUMongoDBCluster

