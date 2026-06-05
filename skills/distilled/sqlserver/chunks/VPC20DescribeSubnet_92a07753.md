# HTTP: VPC2.0|DescribeSubnet

产品: sqlserver | 场景: SQLServer综合测试-Quatity (sqlserver/sqlserver/data (9).json)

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
    "1"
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
    "Limit": 9999,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ShowAvailableIPs": true
  },
  "Product": "VPC2.0",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
