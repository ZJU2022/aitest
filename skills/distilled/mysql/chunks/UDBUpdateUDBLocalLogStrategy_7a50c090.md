# HTTP: UDB|UpdateUDBLocalLogStrategy

产品: mysql | 场景: 共享型实例-单点测试 (mysql/mysql/data (13).json)

```json
{
  "ApiName": "UpdateUDBLocalLogStrategy",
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
      "Expected": "UpdateUDBLocalLogStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "17"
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
  "Name": "设置Binlog本地保留策略",
  "Parameters": {},
  "Payload": {
    "Action": "UpdateUDBLocalLogStrategy",
    "DBId": "${DBId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SaveHours": 169,
    "SavePercent": 31,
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
