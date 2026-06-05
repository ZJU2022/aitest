# 场景: mongo-跨地域备份

- 产品: mongo
- UUID: ad45aae2-84d1-413b-985a-63ec4e0d45c7
- 来源: mongo/mongo/data (10).json
- 能力: 备份/恢复

## API 流程

BackupUMongoDBCluster → CreateUMongoDBReplSet → DeleteUMongoDBReplSet → DescribeUMongoDBBackupURL → DescribeUMongoDBInstance → GetUMongoDBCrossBackupStrategy → ListUMongoDBBackup → ListUMongoDBCrossBackup → ModifyUMongoDBCrossBackupStrategy → RestoreUMongoDBReplsetByCB → StopUMongoDBCluster

