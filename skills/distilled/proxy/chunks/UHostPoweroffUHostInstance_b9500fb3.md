# HTTP: UHost|PoweroffUHostInstance

产品: proxy | 场景: udbproxy综合测试-告警策略自动化 (proxy/proxy/data (8).json)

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
