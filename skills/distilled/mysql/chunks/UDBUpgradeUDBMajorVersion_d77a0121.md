# HTTP: UDB|UpgradeUDBMajorVersion

产品: mysql | 场景: 大版本升级-大小写敏感测试03-拨测 (mysql/mysql/data (18).json)

```json
{
  "ApiName": "UpgradeUDBMajorVersion",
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
      "Expected": "UpgradeUDBMajorVersionResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 60,
  "Dependency": [
    "19"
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
  "Name": "升级大版本",
  "Parameters": {},
  "Payload": {
    "Action": "UpgradeUDBMajorVersion",
    "DBId": "${DBId}",
    "ParamGroupId": "${GroupId02}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SwitchEndTime": 0,
    "SwitchStartTime": 0,
    "SwitchType": "immediately",
    "TargetDBTypeId": "${TargetDBTypeId}",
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
