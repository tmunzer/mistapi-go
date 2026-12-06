
# Org Apitoken

Organization API token with scoped privileges

**Note:**
`privileges` is required to create the object, but may not be returned in the POST API response. Retrieve the token afterward to inspect it.

*This model accepts additional fields of type interface{}.*

## Structure

`OrgApitoken`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `CreatedBy` | `models.Optional[string]` | Optional, Read-only | email of the token creator / null if creator is deleted |
| `CreatedTime` | `*float64` | Optional, Read-only | When the object has been created, in epoch |
| `Id` | `*uuid.UUID` | Optional, Read-only | Unique ID of the object instance in the Mist Organization |
| `Key` | `*string` | Optional, Read-only | Token secret key. The full API Token is only returned when the API token is created and can only be partially retrieved afterward |
| `LastUsed` | `models.Optional[float64]` | Optional, Read-only | Epoch timestamp when the token was last used, or null if it has not been used |
| `Name` | `string` | Required | Display name of the organization API token |
| `OauthClientId` | `*string` | Optional, Read-only | Composite OAuth2 `client_id` (`<org_id>.<token_id>`) to use when the token is used as an OAuth2 client. Only present when `oauth_enabled`==`true` |
| `OauthEnabled` | `*bool` | Optional | Whether this token can be used as an OAuth2 client. When enabled, the response includes an `oauth_client_id` to use as the OAuth2 `client_id`, and the token `key` is the `client_secret`<br><br>**Default**: `false` |
| `OauthPkceRequired` | `*bool` | Optional | Require PKCE (`code_challenge` with `S256`) on the authorize request for all redirect URIs. PKCE is always enforced for loopback (`http://127.0.0.1[:port]`) redirects regardless of this flag; set this to also mandate it for the pre-registered `https` redirect URIs<br><br>**Default**: `false` |
| `OauthRedirectUris` | `[]string` | Optional | Pre-registered OAuth2 redirect URIs. Each must be an absolute `https` URL and is matched exactly at `/orgs/oauth/authorize`. The loopback URL `http://127.0.0.1[:port]` is always allowed for native/CLI clients and need not be listed |
| `OauthTtl` | `*int` | Optional | Access token TTL in seconds when the token is used as an OAuth2 client<br><br>**Default**: `3600`<br><br>**Constraints**: `<= 86400` |
| `OrgId` | `*uuid.UUID` | Optional, Read-only | Unique identifier of a Mist organization |
| `Privileges` | [`[]models.PrivilegeOrg`](../../doc/models/privilege-org.md) | Optional | List of privileges the token has on the orgs/sites<br><br>**Constraints**: *Minimum Items*: `1`, *Maximum Items*: `10`, *Unique Items Required* |
| `SrcIps` | `[]string` | Optional | List of allowed IP addresses from where the token can be used from. At most 10 IP addresses can be specified. |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
    "github.com/google/uuid"
)

func main() {
    orgApitoken := models.OrgApitoken{
        CreatedBy:            models.NewOptional(models.ToPointer("user@mycorp.com")),
        Id:                   models.ToPointer(uuid.MustParse("53f10664-3ce8-4c27-b382-0ef66432349f")),
        Key:                  models.ToPointer("1qkb...QQCL"),
        LastUsed:             models.NewOptional(models.ToPointer(float64(1690115110))),
        Name:                 "org_token_xyz",
        OauthClientId:        models.ToPointer("bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde"),
        OauthEnabled:         models.ToPointer(false),
        OauthPkceRequired:    models.ToPointer(false),
        OauthRedirectUris:    []string{
            "https://acme.service-now.com/oauth/callback",
        },
        OauthTtl:             models.ToPointer(3600),
        OrgId:                models.ToPointer(uuid.MustParse("a97c1b22-a4e9-411e-9bfd-d8695a0f9e61")),
        Privileges:           []models.PrivilegeOrg{
            models.PrivilegeOrg{
                Role:                 models.PrivilegeOrgRoleEnum_ADMIN,
                Scope:                models.PrivilegeOrgScopeEnum_ORG,
                SiteId:               models.ToPointer(uuid.MustParse("00002366-0000-0000-0000-000000000000")),
                SitegroupId:          models.ToPointer(uuid.MustParse("000006ce-0000-0000-0000-000000000000")),
                View:                 models.ToPointer("view4"),
                Views:                []models.AdminPrivilegeViewEnum{
                    models.AdminPrivilegeViewEnum_LOCATION,
                    models.AdminPrivilegeViewEnum_LOBBYADMIN,
                    models.AdminPrivilegeViewEnum_SWITCHADMIN,
                },
            },
        },
        SrcIps:               []string{
            "63.3.56.0/24",
            "63.3.55.4",
        },
        AdditionalProperties: map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

