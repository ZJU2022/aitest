# HTTP: UDB|CreateUDBInstanceByRecovery

产品: mysql | 场景: 备份回档场景覆盖-具体库表回档新实例-物理备份-拨测 (mysql/mysql/data (16).json)

```json
{
  "ApiName": "CreateUDBInstanceByRecovery",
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
      "Expected": "CreateUDBInstanceByRecoveryResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "22"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DBId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "NewDBId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "具体库表回档新实例",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBInstanceByRecovery",
    "AdminPassword": "${Passwd}",
    "AlarmTemplateId": "",
    "ChargeType": "Month",
    "CouponId": "",
    "EnableIpV6": false,
    "MachineType": "${MachineType}",
    "Name": "全库表回档新实例",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "RecoveryTime": "${BackupTime}",
    "Region": "${Region}",
    "SpecificationType": "${SpecificationType}",
    "SrcDBId": "${DBId}",
    "SubnetId": "",
    "Tables": "test.users",
    "UDBCId": "",
    "UseSSD": false,
    "VPCId": "",
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
