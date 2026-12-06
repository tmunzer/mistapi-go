# Constants Events

```go
constantsEvents := client.ConstantsEvents()
```

## Class Name

`ConstantsEvents`

## Methods

* [List Alarm Definitions](../../doc/controllers/constants-events.md#list-alarm-definitions)
* [List Client Events Definitions](../../doc/controllers/constants-events.md#list-client-events-definitions)
* [List Device Events Definitions](../../doc/controllers/constants-events.md#list-device-events-definitions)
* [List Mx Edge Events Definitions](../../doc/controllers/constants-events.md#list-mx-edge-events-definitions)
* [List Nac Events Definitions](../../doc/controllers/constants-events.md#list-nac-events-definitions)
* [List Other Device Events Definitions](../../doc/controllers/constants-events.md#list-other-device-events-definitions)
* [List System Events Definitions](../../doc/controllers/constants-events.md#list-system-events-definitions)


# List Alarm Definitions

Return alarm type definitions used by alarm search results, alarm templates, and the `alarm` webhook topic. The `example` field shows representative webhook payload content.
HA cluster node names are returned in the `node` field, when applicable.

```go
ListAlarmDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstAlarmDefinition],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: List of Alarm Definitions

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstAlarmDefinition](../../doc/models/const-alarm-definition.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListAlarmDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "default_enabled": true,
    "display": "Device offline",
    "example": {
      "aps": [
        "d420b02000fa"
      ],
      "count": 1,
      "group": "infrastructure",
      "hostnames": [
        "Vendor_AP2"
      ],
      "id": "e70c308f-7007-4866-9ecd-0d01842979ea",
      "last_seen": 1629753888,
      "org_id": "09dac91f-6e73-4100-89f7-698e0fafbb1b",
      "severity": "warn",
      "site_id": "dcfb31a1-d615-4361-8c95-b9dde05aa704",
      "timestamp": 1629753888,
      "type": "device_down"
    },
    "fields": [
      "aps",
      "hostnames"
    ],
    "group": "infrastructure",
    "key": "device_down",
    "marvis_suggestion_category": "string",
    "severity": "warn"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# List Client Events Definitions

Return client event definitions used by client event search and count APIs, including event keys and metadata.

```go
ListClientEventsDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstEvent],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: List of Client Events definitions

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstEvent](../../doc/models/const-event.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListClientEventsDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "display": "11r Association",
    "key": "CLIENT_AUTH_ASSOCIATION_11R"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# List Device Events Definitions

Return device event definitions used by device event search and count APIs and the `device-events` webhook topic, including event keys and metadata.

```go
ListDeviceEventsDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstEvent],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: List of Device Events Definitions

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstEvent](../../doc/models/const-event.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListDeviceEventsDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "description": "AP was assigned to a site",
    "display": "AP Assigned",
    "example": {
      "ap": "5c5b35000001",
      "audit_id": "e9a88814-fa81-5bdc-34b0-84e8735420e5",
      "org_id": "2818e386-8dec-2562-9ede-5b8a0fbbdc71",
      "site_id": "4ac1dcf4-9d8b-7211-65c4-057819f0862b",
      "timestamp": 1552408871,
      "type": "AP_ASSIGNED"
    },
    "key": "AP_ASSIGNED"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# List Mx Edge Events Definitions

Return Mist Edge event definitions used by Mist Edge event search and count APIs, and `mexedge-events` webhook topic.

```go
ListMxEdgeEventsDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstEvent],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: List of MxEdge Events definitions

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstEvent](../../doc/models/const-event.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListMxEdgeEventsDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "description": "Config change on ME was triggered as a result of change made by user",
    "display": "ME Config changed by user",
    "example": {
      "audit_id": "e9a88814-fa81-5bdc-34b0-84e8735420e5",
      "mxcluster_id": "ed4665ed-c9ad-4835-8ca5-dda642765ad3",
      "mxedge_id": "387804a7-3474-85ce-15a2-f9a9684c9c9",
      "org_id": "2818e386-8dec-2562-9ede-5b8a0fbbdc71",
      "service": "mxagent",
      "site_id": "4ac1dcf4-9d8b-7211-65c4-057819f0862b",
      "timestamp": 1552408871,
      "type": "ME_CONFIG_CHANGED_BY_USER"
    },
    "key": "ME_CONFIG_CHANGED_BY_USER"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# List Nac Events Definitions

Return NAC client event definitions used by NAC client event search and count APIs, and `nac-events` webhook topic.

```go
ListNacEventsDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstNacEvent],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: Example response

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstNacEvent](../../doc/models/const-nac-event.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListNacEventsDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "ap": "5c5b355008c0",
    "bssid": "5c5b35548892",
    "cert_cn": "suriyas",
    "cert_expiry": 1711557441,
    "cert_issuer": "/DC=net/DC=jnpr/CN=Juniper Networks Issuing AWS1 CA",
    "cert_san_upn": [
      "suriyas@juniper.net"
    ],
    "cert_serial": "1300103d29e56ef083797bedc2000100103d29",
    "cert_subject": "/CN=suriyas/emailAddress=suriyas@juniper.net",
    "eap_type": "EAP-TLS",
    "nas_vendor": "Mist",
    "org_id": "94de66e8-556a-4d56-8780-a114620a5c42",
    "random_mac": true,
    "site_id": "b5a005ab-47d4-41f7-97bf-733f9cc252dd",
    "ssid": "Test_Suriya-SSID",
    "timestamp": 1685658478.438995,
    "type": "NAC_CLIENT_CERT_CHECK_SUCCESS",
    "username": "suriyas@juniper.net",
    "wcid": "b43637b0-f0d9-0a1d-1ec2-73c394a9f679"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# List Other Device Events Definitions

Return event definitions for other or third-party devices managed or monitored by Mist.

```go
ListOtherDeviceEventsDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstEvent],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: List of Other Device Events definitions

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstEvent](../../doc/models/const-event.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListOtherDeviceEventsDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "display": "Connected to NCM",
    "example": {
      "device_mac": "5c5b351e13b5",
      "mac": "0030447771c0",
      "org_id": "c080ce4d-4e35-4373-bdc4-08df15d257f5",
      "site_id": "1df889ad-9111-4c0e-a00b-8a008b83eb68",
      "text": "Connected to NCM",
      "timestamp": 1675827825.765,
      "type": "CELLULAR_EDGE_CONNECTED_TO_NCM",
      "vendor": "cradlepoint"
    },
    "key": "CELLULAR_EDGE_CONNECTED_TO_NCM"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# List System Events Definitions

Return system event definitions used by system event search APIs.

```go
ListSystemEventsDefinitions(
    ctx context.Context) (
    models.ApiResponse[[]models.ConstEvent],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Response Type

**200**: List of System Events definitions

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.ConstEvent](../../doc/models/const-event.md).

## Example Usage

```go
ctx := context.Background()

apiResponse, err := constantsEvents.ListSystemEventsDefinitions(ctx)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
[
  {
    "display": "AP Disconnect",
    "group": "ap_health",
    "key": "ap_disconnected"
  }
]
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |

