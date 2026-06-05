# HTTP: UDB|DescribeUDBInstancePrice

产品: mysql | 场景: 高可用实例计费验证-云盘 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "DescribeUDBInstancePrice",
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
      "Expected": "${ExpectPrice}",
      "Expression": "DataSet.0.Price",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "DescribeUDBInstancePriceResponse",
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
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认询价正确",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBInstancePrice",
    "ChargeType": "Month",
    "Count": 0,
    "DBTypeId": "${DBTypeId}",
    "DiskSpace": "${DiskSpace}",
    "InstanceMode": "${InstanceMode}",
    "InstanceType": "${InstanceType}",
    "MachineType": "${MachineType}",
    "Quantity": 1,
    "Region": "${Region}",
    "SpecificationType": 1,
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
