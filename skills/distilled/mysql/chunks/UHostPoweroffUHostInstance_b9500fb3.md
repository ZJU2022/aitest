# HTTP: UHost|PoweroffUHostInstance

产品: mysql | 场景: （单点升高可用）基础回归验证05-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "PoweroffUHostInstance",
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
      "Expected": "PoweroffUHostInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "28"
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
  "Name": "关闭云主机",
  "Parameters": {},
  "Payload": {
    "Action": "PoweroffUHostInstance",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UHostId": "${UHostId_1}",
    "Zone": "${Zone}"
  },
  "Product": "UHost",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
