# HTTP: UDAC|AddUDACUMongoDBClusters

产品: mysql | 场景: lfwtest-临时测试 (mysql/mysql/data (12).json)

```json
{
  "ApiName": "AddUDACUMongoDBClusters",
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
      "Expected": "AddUDACUMongoDBClustersResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Domain": "${InnerUrl}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "临时测试",
  "Parameters": {},
  "Payload": {
    "Action": "AddUDACUMongoDBClusters",
    "MongoDBClusterSet.0.ClusterId": "umongodb-rs-1dl9hb1l9s3a",
    "MongoDBClusterSet.0.Region": "test03",
    "ProjectId": "${ProjectId}"
  },
  "Product": "UDAC",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
