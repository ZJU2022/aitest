# HTTP: VPC2.0|DescribeSubnet

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "DescribeSubnet",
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
      "Expected": "DescribeSubnetResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "2"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.0.SubnetId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "SubnetId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取子网信息",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeSubnet",
    "BusinessId": "",
    "IgnoreResource": false,
    "Limit": 100,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ShowAvailableIPs": true,
    "VPCId": "${VPCId}"
  },
  "Product": "VPC2.0",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
