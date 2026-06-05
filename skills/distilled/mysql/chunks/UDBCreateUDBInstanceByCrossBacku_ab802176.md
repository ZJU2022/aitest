# HTTP: UDB|CreateUDBInstanceByCrossBackup

产品: mysql | 场景: 跨地域备份巡检 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "CreateUDBInstanceByCrossBackup",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "CreateUDBInstanceByCrossBackupResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "17"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DBId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "DBId02"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "跨地域备份创建实例 ",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBInstanceByCrossBackup",
    "AdminPassword": "${AdminPassword}",
    "AdminUser": "root",
    "BackupCount": 0,
    "BackupDuration": 0,
    "BackupTime": 0,
    "BackupZone": "",
    "ChargeType": "Month",
    "CouponId": "",
    "CrossBackupId": "${BackupId}",
    "DBSubVersion": "${DBSubVersion}",
    "DBTypeId": "${DBTypeId}",
    "DisableSemisync": false,
    "DiskSpace": "${Diskspace}",
    "InstanceMode": "${InstanceMode}",
    "InstanceType": "${InstanceType}",
    "MachineType": "${MachineType}",
    "MemoryLimit": 0,
    "Name": "跨地域备份创建实例",
    "ParamGroupId": 18,
    "Port": "3306",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "Region": "cn-sh2",
    "SSDType": "",
    "SpecificationType": 1,
    "SubnetId": "",
    "Tag": "Default",
    "VPCId": "",
    "Zone": "cn-sh2-02"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
