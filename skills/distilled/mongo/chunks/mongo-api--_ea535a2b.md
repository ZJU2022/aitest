# 场景: mongo-api覆盖-新-新机型

- 产品: mongo
- UUID: 80c7d818-cb11-432e-8d91-a37e05f3b038
- 来源: mongo/mongo/data (10).json
- 能力: 备份/恢复、升降级/规格/磁盘、计费项、参数模板、实例创建链路

## API 流程

BackupUMongoDBCluster → CreateUMongoDBConfigTemplate → CreateUMongoDBReplSet → DeleteUMongoDBBackupData → DeleteUMongoDBConfigTemplate → DeleteUMongoDBReplSet → DescribeUMongoDBBackupMethod → DescribeUMongoDBBackupUsage → DescribeUMongoDBInstance → GetResourceConfigInfo → GetUMongoDBCfgTempItem → GetUMongoDBClusterConfig → GetUMongoDBInstanceResizePrice → GetUMongoDBReplSetPrice → GetUMongoDBReplSetScalePrice → GetUMongoDBShardedClusterPrice → ListUMongoDBBackup → ListUMongoDBConfigTemplate → ListUMongoDBInstances → ListUMongoDBMachineType → ListUMongoDBRecover → ListUMongoDBRestore → ListUMongoDBVersion → ModifyUMongoDBAttribute → ModifyUMongoDBCfgTempItem → ModifyUMongoDBClusterConfig → StopUMongoDBBackup → StopUMongoDBCluster

