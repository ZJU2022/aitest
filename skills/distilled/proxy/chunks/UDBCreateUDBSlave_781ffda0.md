# HTTP: UDB|CreateUDBSlave

产品: proxy | 场景: udbproxy综合测试-5月 (proxy/proxy/data (8).json)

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
  "CreatedAt": 1778049197,
  "DelayTime": 0,
  "Dependency": [
    "18"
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
  "Name": "创建只读从库",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBSlave",
    "AlarmTemplateId": "",
    "ChargeType": "${ChargeType}",
    "CouponId": "",
    "DelaySeconds": 0,
    "DiskSpace": "${Diskspace}",
    "IsCreatePhysically": false,
    "IsLock": false,
    "MachineType": "${MachineType}",
    "Name": "autotest-slave01",
    "ParamGroupId": "",
    "Port": "3306",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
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
