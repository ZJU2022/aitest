# HTTP: UDB|UpgradeUDBVersion

产品: mysql | 场景: 小版本升级07-HA-新实例-拨测-跨可用区 (mysql/mysql/data (15).json)

```json
{
  "ApiName": "UpgradeUDBVersion",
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
      "Expected": "UpgradeUDBVersionResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "10"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "小版本升级",
  "Parameters": {},
  "Payload": {
    "Action": "UpgradeUDBVersion",
    "DBId": "${DBId}",
    "DBSubVersion": "${TargetDBSubVersion}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SwitchEndTime": 0,
    "SwitchStartTime": 0,
    "SwitchType": "immediately",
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
