# HTTP: UDB|CreateUDBInstance

产品: mysql | 场景: 高可用实例计费验证-云盘 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "CreateUDBInstance",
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
      "Expected": "CreateUDBInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "2"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DBId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "DBId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建实例",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBInstance",
    "AdminPassword": "${AdminPassword}",
    "AdminUser": "${AdminUser}",
    "AlarmTemplateId": "",
    "BackupCount": 0,
    "BackupDuration": 0,
    "BackupId": 0,
    "BackupTime": 0,
    "BackupZone": "",
    "CPU": "",
    "CaseSensitivityParam": 0,
    "ChargeType": "Month",
    "ClusterRole": "",
    "CouponId": "",
    "DBSubVersion": "",
    "DBTypeId": "${DBTypeId}",
    "DisableSemisync": false,
    "DiskSpace": "${DiskSpace}",
    "EnableIPv6": false,
    "InstanceMode": "${InstanceMode}",
    "InstanceType": "${InstanceType}",
    "MachineType": "${MachineType}",
    "MemoryLimit": "",
    "Name": "高可用实例计费测试",
    "ParamGroupId": "${GroupId01}",
    "Port": 3306,
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "Region": "${Region}",
    "SSDType": "",
    "SpecificationType": "${SpecificationType}",
    "SubnetId": "",
    "Tag": "",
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
