# How To

## Start the Ministack

1. Run `docker compose up` inside the `AWS` folder.

## Writing the Go Lambda Function

This is a simple Go Lambda Handler. It receives an API Gateway Proxy request and respond with a JSON Object.

1. Install all dependencies listed in `go.mod` with `go mod download`.
2. Now, build the binary using: `GOOS=linux GOARCH=amd64 go build -o bootstrap main.go`
   This creates a binary named `bootstrap`, which is the entry point for Go Lambda.
3. You must zip the binary before uploading it to Lambda using `zip function.zip bootstrap` command for Linux / Mac.

## Lambda

### 01. Create a Lambda Function

API Gateway needs a backend to forward requests to. We'll create a simple Lambda that returns a JSON response.

**Input**

```bash
aws lambda create-function \
--function-name hello-go-lambda \
--runtime provided.al2\
--handler main \
--zip-file fileb://function.zip \
--role arn:aws:iam::000000000000:role/<your-lambda-execution-role>
```

**Output**

```json
{
  "FunctionName": "canonflow-go-lambda",
  "FunctionArn": "arn:aws:lambda:us-east-1:000000000000:function:canonflow-go-lambda",
  "Runtime": "provided.al2",
  "Role": "arn:aws:iam::000000000000:role/canonflow-lambda-role"
}
```

> Lambda Function Name: canonflow-go-lambda

> ARN Lambda: arn:aws:iam::000000000000:role/canonflow-lambda-role

## API Gateway

### 01. Create the REST API

Create the API and save the returned id — we'll use it in every subsequent command.

**Input**

```bash
aws apigateway create-rest-api \
--name "canonflow-api" \
--endpoint-configuration types=EDGE \
--endpoint-url http://localhost:4566
```

> **API_ID** = 4ecd9a13

### 02. Get the Root Resource ID

Every REST API starts with a root resource /. Get its ID to create child resources under it.

**Input**

```bash
aws apigateway get-resources \
--rest-api-id <API_ID> \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "items": [
    {
      "id": "2ac8d5fd",
      "pathPart": "",
      "path": "/",
      "resourceMethods": {}
    }
  ]
}
```

> **ROOT_ID** = 2ac8d5fd

### 03. Create a Resource Path and POST Method

Create a /canonflow-post resource under root, then add a POST method with API Key Required

**Input**

```bash
aws apigateway create-resource \
--rest-api-id <API_ID> \
--parent-id <ROOT_ID> \
--path-part "canonflow-post" \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "id": "ed9ed0e8",
  "parentId": "2ac8d5fd",
  "pathPart": "canonflow-post",
  "path": "/canonflow-post",
  "resourceMethods": {}
}
```

> **Resource ID** = ed9ed0e8

<br />

**Input**

```bash
aws apigateway put-method \
--rest-api-id <API_ID> \
--resource-id <RESOURCE_ID> \
--http-method POST \
--authorization-type NONE \
--api-key-required \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "httpMethod": "POST",
  "authorizationType": "NONE",
  "apiKeyRequired": true,
  "operationName": "",
  "requestParameters": {},
  "requestModels": {},
  "methodResponses": {}
}
```

### 04. Connect the method to Lambda

#### Wire the POST method to the Lambda function via a Lambda proxy integration, then set a 200 method response

**Input**

```bash
aws apigateway put-integration \
--rest-api-id <API_ID> \
--resource-id <RESOURCE_ID> \
--http-method POST \
--type AWS_PROXY \
--integration-http-method POST \
--uri "arn:aws:apigateway:us-east-1:lambda:path/2015-03-31/functions/arn:aws:lambda:us-east-1:000000000000:function:canonflow-go-lambda/invocations"
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "type": "AWS_PROXY",
  "httpMethod": "POST",
  "uri": "arn:aws:apigateway:us-east-1:lambda:path/2015-03-31/functions/arn:aws:lambda:us-east-1:000000000000:function:canonflow-go-lambda/invocations",
  "connectionType": "INTERNET",
  "requestParameters": {},
  "requestTemplates": {},
  "passthroughBehavior": "WHEN_NO_MATCH",
  "timeoutInMillis": 29000,
  "cacheNamespace": "ed9ed0e8",
  "cacheKeyParameters": [],
  "integrationResponses": {}
}
```

<br />

**Input**

```bash
aws apigateway put-method-response \
--rest-api-id <API_ID> \
--resource-id <RESOURCE_ID> \
--http-method POST \
--status-code 200 \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "statusCode": "200",
  "responseParameters": {},
  "responseModels": {}
}
```

### 05. Deploy the API to a stage

You must deploy **before** creating a **usage plan**. Stages act like **environment** (dev, staging, prod, etc.)

**Input**

```bash
aws apigateway create-deployement \
--rest-api-id <API_ID> \
--stage-name dev \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "id": "822fda6e",
  "description": "",
  "createdDate": "2026-04-23T20:34:46+07:00",
  "apiSummary": {
    "/canonflow-post": {
      "POST": {
        "apiKeyRequired": true
      }
    }
  }
}
```

### 06. Create an API Key

Create the key, enable it, and save its ID and Value. You need both for the usage plan and for testing.

**Input**

```bash
aws apigateway create-api-key \
--name "canonflow-key" \
--enabled \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "id": "477cdf49",
  "value": "20fbf3da088b42b396d96e2a04bbb982",
  "name": "canonflow-key",
  "description": "",
  "enabled": true,
  "createdDate": "2026-04-23T20:38:27+07:00",
  "lastUpdatedDate": "2026-04-23T20:38:27+07:00",
  "stageKeys": [],
  "tags": {}
}
```

> KEY_ID = 477cdf49
> KEY_VALUE = 20fbf3da088b42b396d96e2a04bbb982

### 07. Create a Usage Plan and Link everything

A Usage Plan ties an API Key to a specific API Stage. Without this, the key will not be recognized even if provided.

**Input**

```bash
aws apigateway create-usage-plan \
--name "canonflow-usage-plan" \
--api-stages "apiId=<KEY_ID>,stage=dev" \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "id": "a5623af1",
  "name": "canonflow-usage-plan",
  "description": "",
  "apiStages": [
    {
      "apiId": "4ecd9a13",
      "stage": "dev"
    }
  ],
  "throttle": {},
  "quota": {},
  "tags": {}
}
```

> PLAN_ID = a5623af1

### 08. Add the API Key to the Usage Plan

**Input**

```bash
aws apigateway create-usage-plan-key \
--usage-plan-id <PLAN_ID> \
--key-id <KEY_ID> \
--key-type API_KEY \
--endpoint-url http://localhost:4566
```

**Output**

```json
{
  "id": "477cdf49",
  "type": "API_KEY",
  "value": "20fbf3da088b42b396d96e2a04bbb982",
  "name": "canonflow-key"
}
```

### 09. Call the API

```bash
curl --request POST \
--url http://<API_ID>.execute-api.localhost:4566/dev/canonflow-post \
--header 'Content-Type: application/json' \
--header 'User-Agent: insomnia/12.4.0' \
--header 'X-Api-Key: <API_KEY>'
```

> Since we're using LocalStack to simulate AWS locally, API key validation is not enforced, so passing the `x-api-key` header **is not required**.

![alt text](image.png)
