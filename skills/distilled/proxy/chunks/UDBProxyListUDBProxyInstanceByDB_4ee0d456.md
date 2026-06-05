# HTTP: UDBProxy|ListUDBProxyInstanceByDB

产品: proxy | 场景: udbproxy综合测试-5月 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "ListUDBProxyInstanceByDB",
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
      "Expected": "RunningState",
      "Expression": "UDBProxyBaseItems.#(ID==\"${UDBProxyID}\").State",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778049197,
  "DelayTime": 0,
  "Dependency": [
    "12"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "UDBProxyBaseItems.#(ID==\"${UDBProxyID}\").InstanceVersion",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "ProxyVersion"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 30,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确保代理状态正常",
  "Parameters": {},
  "Payload": {
    "Action": "ListUDBProxyInstanceByDB",
    "DBID": "${DBId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UDBProxy",
  "Recycle": false,
  "RetryTime": 20,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
