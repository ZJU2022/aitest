# HTTP: UHost|TerminateUHostInstance

产品: proxy | 场景: udbproxy综合测试-告警策略自动化 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "TerminateUHostInstance",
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
      "Expected": "TerminateUHostInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 60,
  "Dependency": [
    "21"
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
  "Name": "删除云主机uhost",
  "Parameters": {},
  "Payload": {
    "Action": "TerminateUHostInstance",
    "Destroy": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ReleaseEIP": true,
    "ReleaseUDisk": true,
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
