# HTTP: UMon|GetMetric

产品: mysql | 场景: 基础回归验证01-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "GetMetric",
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
      "Expected": "GetMetricResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 20,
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
  "Name": "获取监控数据",
  "Parameters": {},
  "Payload": {
    "Action": "GetMetric",
    "BeginTime": 0,
    "EndTime": 0,
    "MetricName.0": "ConnectionMaxFlag",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ResourceId": "${DBId}",
    "ResourceType": "udb",
    "TimeRange": 0,
    "Zone": "${Zone}"
  },
  "Product": "UMon",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
