# Orgs Stats-Assets

```go
orgsStatsAssets := client.OrgsStatsAssets()
```

## Class Name

`OrgsStatsAssets`

## Methods

* [Count Org Assets by Distance Field](../../doc/controllers/orgs-stats-assets.md#count-org-assets-by-distance-field)
* [List Org Assets Stats](../../doc/controllers/orgs-stats-assets.md#list-org-assets-stats)
* [Search Org Assets](../../doc/controllers/orgs-stats-assets.md#search-org-assets)


# Count Org Assets by Distance Field

Count organization asset statistics grouped by a distinct asset attribute, such as MAC address, site, map, iBeacon, AltBeacon or Eddystone identifiers, asset name, device name, or the source that identified the asset. Defaults to `site_id`.

```go
CountOrgAssetsByDistanceField(
    ctx context.Context,
    orgId uuid.UUID,
    distinct *models.OrgAssetCountDistinctEnum,
    limit *int) (
    models.ApiResponse[models.ResponseCount],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `orgId` | `uuid.UUID` | Template, Required | - |
| `distinct` | [`*models.OrgAssetCountDistinctEnum`](../../doc/models/org-asset-count-distinct-enum.md) | Query, Optional | Field used to group this count response. enum: `altbeacon_major`, `altbeacon_minor`, `altbeacon_uuid`, `by`, `device_name`, `eddystone_uid_instance`, `eddystone_uid_namespace`, `eddystone_url`, `ibeacon_major`, `ibeacon_minor`, `ibeacon_uuid`, `mac`, `map_id`, `name`, `site_id`<br><br>**Default**: `"site_id"` |
| `limit` | `*int` | Query, Optional | Maximum number of results to return per page<br><br>**Default**: `100`<br><br>**Constraints**: `>= 0` |

## Response Type

**200**: Result of Count

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [models.ResponseCount](../../doc/models/response-count.md).

## Example Usage

```go
ctx := context.Background()

orgId := uuid.MustParse("000000ab-00ab-00ab-00ab-0000000000ab")

distinct := models.OrgAssetCountDistinctEnum_SITEID

limit := 100

apiResponse, err := orgsStatsAssets.CountOrgAssetsByDistanceField(ctx, orgId, &distinct, &limit)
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
  "distinct": "string",
  "end": 0,
  "limit": 0,
  "results": [
    {
      "count": 0,
      "property": "string"
    }
  ],
  "start": 0,
  "total": 0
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


# List Org Assets Stats

List BLE asset location and advertisement statistics for the organization over an optional time window, including map coordinates, RSSI, zones, and iBeacon or Eddystone fields.

```go
ListOrgAssetsStats(
    ctx context.Context,
    orgId uuid.UUID,
    start *string,
    end *string,
    duration *string,
    limit *int,
    page *int) (
    models.ApiResponse[[]models.StatsAsset],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `orgId` | `uuid.UUID` | Template, Required | - |
| `start` | `*string` | Query, Optional | Lower bound of the time range, as an epoch timestamp in seconds or a relative value such as `-1d` or `-1w` |
| `end` | `*string` | Query, Optional | Upper bound of the time range, as an epoch timestamp in seconds or a relative value such as `-1d`, `-2h`, or `now` |
| `duration` | `*string` | Query, Optional | Time range duration for the query, using relative units such as `10m`, `7d`, or `2w`<br><br>**Default**: `"1d"` |
| `limit` | `*int` | Query, Optional | Maximum number of results to return per page<br><br>**Default**: `100`<br><br>**Constraints**: `>= 0` |
| `page` | `*int` | Query, Optional | Select the page number to return when using page-based pagination; starts at `1`<br><br>**Default**: `1`<br><br>**Constraints**: `>= 1` |

## Response Type

**200**: OK

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [[]models.StatsAsset](../../doc/models/stats-asset.md).

## Example Usage

```go
ctx := context.Background()

orgId := uuid.MustParse("000000ab-00ab-00ab-00ab-0000000000ab")

duration := "10m"

limit := 100

page := 1

apiResponse, err := orgsStatsAssets.ListOrgAssetsStats(ctx, orgId, nil, nil, &duration, &limit, &page)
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
    "_ttl": 86400,
    "battery_voltage": 3370,
    "by": "asset",
    "device_id": "00000000-0000-0000-1000-5c5b35000001",
    "device_name": "BLE Device",
    "eddystone_uid_instance": "5c5b35000001",
    "eddystone_uid_namespace": "2818e3868dec25629ede",
    "eddystone_url_url": "https://www.abc.com",
    "ibeacon_major": 13,
    "ibeacon_minor": 138,
    "ibeacon_uuid": "f3f17139-704a-f03a-2786-0400279e37c3",
    "id": "845a23bf-bed9-e43c-4c86-6fa474be7ae5",
    "last_seen": 1480716946,
    "mac": "4a0222000e31",
    "manufacture": "Asset Manufacturer Name",
    "map_id": "63eda950-c6da-11e4-a628-60f81dd250cc",
    "mfg_company_id": 935,
    "mfg_data": "648520a1020000",
    "name": "Asset Name",
    "rssi": -45,
    "rssizones": [
      {
        "id": "478f6eca-6276-4993-bfeb-5bcbbbbacf08",
        "since": 0
      }
    ],
    "service_packets": [
      {
        "data": "640",
        "last_rx_time": 1645855923,
        "rx_cnt": 213065,
        "uuid": "00003e10-0000-1000-8000-00805f9b34fb"
      }
    ],
    "temperature": 23.5,
    "x": 51.0,
    "y": 29.0,
    "zones": [
      {
        "id": "477f6eca-6276-4993-bfeb-5ccbbbbadf08",
        "since": 0
      }
    ]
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


# Search Org Assets

Search BLE asset statistics with filters for site, MAC address, asset name, map, iBeacon, AltBeacon or Eddystone identifiers, the source that identified the asset, reporting AP MAC address, RSSI, beam, and time range. Supports pagination and sorting.

```go
SearchOrgAssets(
    ctx context.Context,
    orgId uuid.UUID,
    siteId *string,
    mac *string,
    deviceName *string,
    name *string,
    mapId *string,
    ibeaconUuid *string,
    ibeaconMajor *string,
    ibeaconMinor *string,
    altbeaconUuid *string,
    altbeaconMajor *string,
    altbeaconMinor *string,
    eddystoneUidNamespace *string,
    eddystoneUidInstance *string,
    eddystoneUrl *string,
    by *string,
    apMac *string,
    beam *int,
    rssi *int,
    limit *int,
    start *string,
    end *string,
    duration *string,
    sort *string,
    searchAfter *string) (
    models.ApiResponse[models.ResponseStatsAssets],
    error)
```

## Authentication

This endpoint requires [apiToken](../../doc/auth/custom-header-signature.md) **OR** [csrfToken](../../doc/auth/custom-header-signature-1.md) **OR** [oauth2](../../doc/auth/oauth-2-authorization-code-grant.md)

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `orgId` | `uuid.UUID` | Template, Required | - |
| `siteId` | `*string` | Query, Optional | Filter results by site identifier |
| `mac` | `*string` | Query, Optional | Filter results by MAC address. Accepts multiple comma-separated values. |
| `deviceName` | `*string` | Query, Optional | Filter asset results by reporting device name |
| `name` | `*string` | Query, Optional | Filter results by name. Accepts multiple comma-separated values. |
| `mapId` | `*string` | Query, Optional | Filter results by map identifier |
| `ibeaconUuid` | `*string` | Query, Optional | Filter asset results by iBeacon UUID. Accepts multiple comma-separated values. |
| `ibeaconMajor` | `*string` | Query, Optional | Filter asset results by iBeacon major value. Accepts multiple comma-separated values. |
| `ibeaconMinor` | `*string` | Query, Optional | Filter asset results by iBeacon minor value. Accepts multiple comma-separated values. |
| `altbeaconUuid` | `*string` | Query, Optional | Filter asset results by AltBeacon UUID. Accepts multiple comma-separated values. |
| `altbeaconMajor` | `*string` | Query, Optional | Filter asset results by AltBeacon major value. Accepts multiple comma-separated values. |
| `altbeaconMinor` | `*string` | Query, Optional | Filter asset results by AltBeacon minor value. Accepts multiple comma-separated values. |
| `eddystoneUidNamespace` | `*string` | Query, Optional | Filter asset results by Eddystone UID namespace |
| `eddystoneUidInstance` | `*string` | Query, Optional | Filter asset results by Eddystone UID instance |
| `eddystoneUrl` | `*string` | Query, Optional | Filter asset results by Eddystone URL |
| `by` | `*string` | Query, Optional | Filter asset results by the source that identified the asset (e.g. `assetfilter`) |
| `apMac` | `*string` | Query, Optional | Filter asset results by reporting AP MAC address. Accepts multiple comma-separated values. |
| `beam` | `*int` | Query, Optional | Filter asset results by beam value. Accepts multiple comma-separated integer values. |
| `rssi` | `*int` | Query, Optional | Filter asset results by RSSI value. Accepts multiple comma-separated integer values. |
| `limit` | `*int` | Query, Optional | Maximum number of results to return per page<br><br>**Default**: `100`<br><br>**Constraints**: `>= 0` |
| `start` | `*string` | Query, Optional | Lower bound of the time range, as an epoch timestamp in seconds or a relative value such as `-1d` or `-1w` |
| `end` | `*string` | Query, Optional | Upper bound of the time range, as an epoch timestamp in seconds or a relative value such as `-1d`, `-2h`, or `now` |
| `duration` | `*string` | Query, Optional | Time range duration for the query, using relative units such as `10m`, `7d`, or `2w`<br><br>**Default**: `"1d"` |
| `sort` | `*string` | Query, Optional | On which field the list should be sorted, -prefix represents DESC order<br><br>**Default**: `"timestamp"` |
| `searchAfter` | `*string` | Query, Optional | Pagination cursor for retrieving subsequent pages of results. This value is automatically populated by Mist in the `next` URL from the previous response and should not be manually constructed. |

## Response Type

**200**: OK

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [models.ResponseStatsAssets](../../doc/models/response-stats-assets.md).

## Example Usage

```go
ctx := context.Background()

orgId := uuid.MustParse("000000ab-00ab-00ab-00ab-0000000000ab")

mac := "5c5b53010101,5c5b53020202"

name := "name-a,name-b"

ibeaconUuid := "00000000-0000-0000-0000-000000000001,00000000-0000-0000-0000-000000000002"

ibeaconMajor := "59788,902"

ibeaconMinor := "8385,4432"

altbeaconUuid := "00000000-0000-0000-0000-000000000001,00000000-0000-0000-0000-000000000002"

altbeaconMajor := "59788,902"

altbeaconMinor := "8385,4432"

by := "assetfilter"

apMac := "5c5b53010101,5c5b53020202"

limit := 100

duration := "10m"

sort := "-site_id"

apiResponse, err := orgsStatsAssets.SearchOrgAssets(ctx, orgId, nil, &mac, nil, &name, nil, &ibeaconUuid, &ibeaconMajor, &ibeaconMinor, &altbeaconUuid, &altbeaconMajor, &altbeaconMinor, nil, nil, nil, &by, &apMac, nil, nil, &limit, nil, nil, &duration, &sort, nil)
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
  "end": 0,
  "limit": 0,
  "next": "string",
  "results": [
    {
      "battery_voltage": 0,
      "eddystone_uid_instance": "string",
      "eddystone_uid_namespace": "string",
      "eddystone_url_url": "string",
      "ibeacon_major": 1,
      "ibeacon_minor": 1,
      "ibeacon_uuid": "1f89bc00-d0af-481b-82fe-a6629259a39f",
      "last_seen": 0,
      "mac": "string",
      "map_id": "09d2b626-2e4e-45ef-a3c4-e6aeb6c83db1",
      "name": "string",
      "rssizones": [
        {
          "id": "476f6eca-6276-4993-bfeb-5dcbbbbaef08",
          "since": 0
        }
      ],
      "x": 0,
      "y": 0,
      "zones": [
        {
          "id": "475f6eca-6276-4993-bfeb-5ecbbbbf6f08",
          "since": 0
        }
      ]
    }
  ],
  "start": 0,
  "total": 0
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

