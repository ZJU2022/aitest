# HTTP: UGroup|ModifyTag

产品: mysql | 场景: 共享型实例-单点测试 (mysql/mysql/data (13).json)

```json
{
  "ApiName": "ModifyTag",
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
      "Expected": "ModifyTagResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "20"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "修改业务组",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyTag",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ResourceId": "${DBId}",
    "Tag": "autotest",
    "Zone": "${Zone}"
  },
  "Product": "UGroup",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
