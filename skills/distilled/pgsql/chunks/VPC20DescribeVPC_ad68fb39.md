# HTTP: VPC2.0|DescribeVPC

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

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
  "DelayTime": 0,
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "\"Name\":\\s*\"DefaultVPC\".*?\"VPCId\":\\s*\"(uvnet-[a-z0-9]+)\"",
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
  "Name": "获取VPC信息",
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
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
