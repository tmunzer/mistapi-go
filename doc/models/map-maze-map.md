
# Map Maze Map

MazeMap map import configuration. Either `config` or `campus_id` is required, the request is rejected if both are absent

## Structure

`MapMazeMap`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `BuildingId` | `*string` | Optional | Optional. Identifier for a specific building within the campus |
| `CampusId` | `*string` | Optional | Required if `config` is not provided. Identifier used to load the corresponding campus map |
| `Config` | `*string` | Optional | Required if `campus_id` is not provided. The Web App Configuration identifier used to load the map's settings |
| `FloorId` | `string` | Required | Identifier for the floor to display when MazeMap loads |
| `Url` | `string` | Required | Base URL of the MazeMap |
| `VendorName` | `string` | Required, Constant | The vendor ‘maze_map’. enum: `maze_map`<br><br>**Value**: `"maze_map"` |
| `ViewAccessToken` | `*string` | Optional | Optional. Access token required to load a private MazeMap |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    mapMazeMap := models.MapMazeMap{
        BuildingId:           models.ToPointer("1"),
        CampusId:             models.ToPointer("1"),
        Config:               models.ToPointer("HPELasVegas"),
        FloorId:              "1",
        Url:                  "https://use.mazemap.com",
        VendorName:           "maze_map",
        ViewAccessToken:      models.ToPointer("view_access_token8"),
    }

}
```

