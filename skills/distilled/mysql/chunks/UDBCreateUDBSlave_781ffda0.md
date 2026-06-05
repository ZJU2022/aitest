# HTTP: UDB|CreateUDBSlave

产品: mysql | 场景: 从库实例计费验证 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "CreateUDBSlave",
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
      "Expected": "CreateUDBSlaveResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "4"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DBId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "SlaveDBId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建从库",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBSlave",
    "AlarmTemplateId": "",
    "ChargeType": "${ChargeType}",
    "CouponId": "",
    "DelaySeconds": 0,
    "DiskSpace": "${DiskSpace}",
    "IsCreatePhysically": false,
    "IsLock": false,
    "MachineType": "${MachineType}",
    "MemoryLimit": "${MemoryLimit}",
    "Name": "autotest-slave01",
    "ParamGroupId": "",
    "Port": "${Port}",
    "ProjectId": "${ProjectId}",
    "Quantity": "",
    "Region": "${Region}",
    "SSDType": "",
    "SpecificationType": "${SpecificationType}",
    "SrcId": "${DBId}",
    "SubnetId": "",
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
