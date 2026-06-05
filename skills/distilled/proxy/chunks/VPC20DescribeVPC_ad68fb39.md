# HTTP: VPC2.0|DescribeVPC

产品: proxy | 场景: udbproxy综合测试-5月 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "DescribeVPC",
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
      "Expected": "DescribeVPCResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778049704,
  "DelayTime": 0,
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "\"Name\":\\s?\"DefaultVPC\".*?\"VPCId\":\\s?\"(uvnet-\\w+)\"",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 2,
      "TargetVariableName": "VPCId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "拿到DefaultVPC的VPCId ",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeVPC",
    "Limit": 500,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}"
  },
  "Product": "VPC2.0",
  "Recycle": false,
  "RetryTime": 0,
  "Tag": [
    "copy"
  ],
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
