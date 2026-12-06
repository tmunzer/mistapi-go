
# Site Template

Site template containing auto-upgrade settings, template variables, and optionally a collection of device-type template ids and sitegroups. When a site references a site template via its `sitetemplate_id`, each template id below that the site has not set itself is backfilled from the site template (the site's own assignment always wins), and the template `sitegroup_ids` are added to the site's sitegroup membership

*This model accepts additional fields of type interface{}.*

## Structure

`SiteTemplate`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AlarmtemplateId` | `models.Optional[uuid.UUID]` | Optional | Alarm Template ID backfilled to sites using this template |
| `AptemplateId` | `models.Optional[uuid.UUID]` | Optional | AP Template ID backfilled to sites using this template |
| `AutoUpgrade` | [`*models.SiteTemplateAutoUpgrade`](../../doc/models/site-template-auto-upgrade.md) | Optional | Automatic upgrade settings applied by a site template |
| `GatewaytemplateId` | `models.Optional[uuid.UUID]` | Optional | Gateway Template ID backfilled to sites using this template |
| `Name` | `*string` | Optional | Display name of the site template |
| `NetworktemplateId` | `models.Optional[uuid.UUID]` | Optional | Network Template ID backfilled to sites using this template |
| `RftemplateId` | `models.Optional[uuid.UUID]` | Optional | RF Template ID backfilled to sites using this template |
| `RoutertemplateId` | `models.Optional[uuid.UUID]` | Optional | Router Template ID backfilled to sites using this template |
| `SecpolicyId` | `models.Optional[uuid.UUID]` | Optional | SecPolicy ID backfilled to sites using this template |
| `SitegroupIds` | `[]uuid.UUID` | Optional | Site group identifiers for groups this site belongs to |
| `Vars` | `map[string]string` | Optional | Dictionary of name->value, the vars can then be used in Wlans. This can overwrite those from Site Vars |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
    "github.com/google/uuid"
)

func main() {
    siteTemplate := models.SiteTemplate{
        AlarmtemplateId:      models.NewOptional(models.ToPointer(uuid.MustParse("684dfc5c-fe77-2290-eb1d-ef3d677fe168"))),
        AptemplateId:         models.NewOptional(models.ToPointer(uuid.MustParse("16bdf952-ade2-4491-80b0-85ce506c760b"))),
        AutoUpgrade:          models.ToPointer(models.SiteTemplateAutoUpgrade{
            DayOfWeek:            models.ToPointer(models.DayOfWeekEnum_SUN),
            Enabled:              models.ToPointer(false),
            TimeOfDay:            models.ToPointer("time_of_day0"),
            Version:              models.ToPointer("version2"),
        }),
        GatewaytemplateId:    models.NewOptional(models.ToPointer(uuid.MustParse("6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f"))),
        Name:                 models.ToPointer("name6"),
        NetworktemplateId:    models.NewOptional(models.ToPointer(uuid.MustParse("12ae9bd2-e0ab-107b-72e8-a7a005565ec2"))),
        RftemplateId:         models.NewOptional(models.ToPointer(uuid.MustParse("bb8a9017-1e36-5d6c-6f2b-551abe8a76a2"))),
        RoutertemplateId:     models.NewOptional(models.ToPointer(uuid.MustParse("1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11"))),
        SecpolicyId:          models.NewOptional(models.ToPointer(uuid.MustParse("3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef"))),
        Vars:                 map[string]string{
            "RADIUS_IP1": "172.31.2.5",
            "RADIUS_SECRET": "11s64632d",
        },
        AdditionalProperties: map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

