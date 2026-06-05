# HTTP: UNet|DescribeEIP

产品: mysql | 场景: （单点升高可用）基础回归验证05-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "DescribeEIP",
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
      "Expected": "DescribeEIPResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "6"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "EIPSet.0.EIPAddr.0.IP",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "UhostEIP"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "拿到EIP",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeEIP",
    "EIPIds.0": "${EIPId}",
    "Limit": 0,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}"
  },
  "Product": "UNet",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
