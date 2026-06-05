# 场景: 自动回收-mongo

- 产品: mongo
- UUID: 9a9a2063-bfef-4c5b-90b8-c6e6f0f4cfb5
- 来源: mongo/mongo/data (10).json
- 能力: 资源回收

## API 流程

DeleteUMongoDBReplSet → DeleteUMongoDBShardedCluster → DescribeUMongoDBInstance → ListUMongoDBInstances → StopUMongoDBCluster

