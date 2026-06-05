# HTTP: VPC2.0|DescribeVPC

产品: sqlserver | 场景: SQLServer综合测试-Quatity (sqlserver/sqlserver/data (9).json)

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
    "Limit": 9999,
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
