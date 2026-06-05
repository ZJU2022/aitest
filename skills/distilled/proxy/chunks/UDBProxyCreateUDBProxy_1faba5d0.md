# HTTP: UDBProxy|CreateUDBProxy

产品: proxy | 场景: udbproxy综合测试-5月 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "CreateUDBProxy",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778049197,
  "DelayTime": 0,
  "Dependency": [
    "11"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "UDBProxyID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "UDBProxyID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建代理服务-未打开只读从库统一开启",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBProxy",
    "AlertStrategyID": "${AlertStrategyID}",
    "ChargeType": "${ChargeType}",
    "IncludeReplica": false,
    "MachineTypeID": "${MachineTypeID}",
    "Name": "${ProxyName}",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UDBMasterID": "${DBId}",
    "Zone": "${Zone}"
  },
  "Product": "UDBProxy",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
