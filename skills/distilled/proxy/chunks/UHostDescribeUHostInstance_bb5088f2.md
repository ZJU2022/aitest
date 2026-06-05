# HTTP: UHost|DescribeUHostInstance

产品: proxy | 场景: udbproxy综合测试-5月 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "DescribeUHostInstance",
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
      "Expected": "DescribeUHostInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778049704,
  "DelayTime": 10,
  "Dependency": [
    "5"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "UHostSet.0.IPSet.1.IPId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "EIPId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "拿到EIPId ",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUHostInstance",
    "EpcInstance": false,
    "IsolationGroup": "",
    "LifeCycle": 0,
    "Limit": 0,
    "NoEIP": false,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ResourceType": "",
    "SubnetId": "",
    "Tag": "",
    "UDiskIdForAttachment": "",
    "UHostIds.0": "${UHostId_1}",
    "VPCId": "",
    "Zone": "${Zone}"
  },
  "Product": "UHost",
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
