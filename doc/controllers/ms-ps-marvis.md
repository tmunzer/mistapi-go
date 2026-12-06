# MS Ps Marvis

```go
mSPsMarvis := client.MSPsMarvis()
```

## Class Name

`MSPsMarvis`


# Count Msps Marvis Actions

Return distinct counts of Marvis actions for this MSP grouped by the requested field, such as organization or status.

```go
CountMspsMarvisActions(
    ctx context.Context,
    mspId uuid.UUID,
    distinct *models.MspMarvisSuggestionsCountDistinctEnum,
    limit *int) (
    models.ApiResponse[models.ResponseCountMarvisActions],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `mspId` | `uuid.UUID` | Template, Required | - |
| `distinct` | [`*models.MspMarvisSuggestionsCountDistinctEnum`](../../doc/models/msp-marvis-suggestions-count-distinct-enum.md) | Query, Optional | Field used to group this count response. enum: `org_id`, `status`<br><br>**Default**: `"org_id"` |
| `limit` | `*int` | Query, Optional | Maximum number of results to return per page<br><br>**Default**: `100`<br><br>**Constraints**: `>= 0` |

## Response Type

**200**: Marvis Actions Count

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [models.ResponseCountMarvisActions](../../doc/models/response-count-marvis-actions.md).

## Example Usage

```go
ctx := context.Background()

mspId := uuid.MustParse("000000ab-00ab-00ab-00ab-0000000000ab")

distinct := models.MspMarvisSuggestionsCountDistinctEnum_ORGID

limit := 100

apiResponse, err := mSPsMarvis.CountMspsMarvisActions(ctx, mspId, &distinct, &limit)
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
{
  "distinct": "status",
  "limit": 1000,
  "results": [
    {
      "count": 24,
      "status": "002e176a-0000-000-1111-002e208b20e1"
    },
    {
      "count": 12,
      "status": "2d3f176a-0000-000-2222-002e208f176a"
    },
    {
      "count": 15,
      "status": "08b2176a-0000-000-3333-002e208b2d3f"
    }
  ],
  "total": 3
}
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |

