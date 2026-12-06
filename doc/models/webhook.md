
# Webhook

Webhook configuration for delivering selected Mist events to an external destination

*This model accepts additional fields of type interface{}.*

## Structure

`Webhook`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AssetfilterIds` | `[]uuid.UUID` | Optional | Only if `type`==`asset-raw-rssi`. List of ids to associated asset filters. These filters will be applied to messages routed to a filtered-asset-rssi webhook |
| `CreatedTime` | `*float64` | Optional, Read-only | When the object has been created, in epoch |
| `DefaultAction` | [`*models.WebhookActionEnum`](../../doc/models/webhook-action-enum.md) | Optional | Webhook filtering action. enum: `permit`, `block`<br><br>**Default**: `"permit"` |
| `Enabled` | `*bool` | Optional | Whether webhook is enabled<br><br>**Default**: `true` |
| `ForSite` | `*bool` | Optional, Read-only | Whether this webhook is scoped to a site rather than the organization |
| `Headers` | `models.Optional[map[string]string]` | Optional | If `type`=`http-post`, additional custom HTTP headers to add. The headers name and value must be string, total bytes of headers name and value must be less than 1000 |
| `Id` | `*uuid.UUID` | Optional, Read-only | Unique ID of the object instance in the Mist Organization |
| `ModifiedTime` | `*float64` | Optional, Read-only | When the object has been modified for the last time, in epoch |
| `Name` | `models.Optional[string]` | Optional | Display name of the webhook |
| `Oauth2ClientId` | `*string` | Optional | Required when `oauth2_grant_type`==`client_credentials`; OAuth2 client identifier used to request an access token |
| `Oauth2ClientSecret` | `*string` | Optional | Required when `oauth2_grant_type`==`client_credentials`; OAuth2 client secret used to request an access token |
| `Oauth2GrantType` | [`*models.WebhookOauth2GrantTypeEnum`](../../doc/models/webhook-oauth-2-grant-type-enum.md) | Optional | required when `type`==`oauth2`. enum: `client_credentials`, `password` |
| `Oauth2Password` | `*string` | Optional | Required when `oauth2_grant_type`==`password`; password used for the OAuth2 token request |
| `Oauth2Scopes` | `[]string` | Optional | Required when `type`==`oauth2`, if provided, will be used in the token request |
| `Oauth2TokenUrl` | `*string` | Optional | Required when `type`==`oauth2`; token endpoint URL used to obtain the OAuth2 access token |
| `Oauth2Username` | `*string` | Optional | Required when `oauth2_grant_type`==`password`; username used for the OAuth2 token request |
| `OrgId` | `*uuid.UUID` | Optional, Read-only | Unique identifier of a Mist organization |
| `Rules` | [`map[string][]models.WebhookRule`](../../doc/models/webhook-rule.md) | Optional | Optional per-topic filtering rules, `map<topic, list<rule>>` keyed by topic name. Useful when the webhook should not receive all messages from a given topic. The rules are executed after the check that the message topic is included in `topics`. The first matching rule's `action` is applied, if no rule matches, the message is accepted by default.<br><br>* **Opt-in**: receive only a subset of a topic's messages, define one or more `accept` rules matching the desired messages, followed by a final catch-all `drop` rule (a rule with no `matching`)<br>* **Opt-out**: receive a topic's messages except some, define one or more `drop` rules matching the messages to exclude<br><br>Notes:<br><br>* An `accept` rule has effect only if a `drop` rule later in the list would otherwise have matched the same message<br>* A rule list with no `drop` rule is a no-op, equivalent to leaving `rules` unset for that topic<br>* An `accept` rule placed after the last `drop` rule is also a no-op<br>* If a topic is in `topics` but has no entry in `rules`, all of its messages are accepted<br>* A topic used as `rules` key is not required to be in `topics`, so that removing a topic from `topics` does not require removing it from `rules` |
| `Secret` | `models.Optional[string]` | Optional | Only if `type`=`http-post`<br><br>when `secret` is provided, two HTTP headers will be added:<br><br>* X-Mist-Signature-v2: HMAC_SHA256(secret, body)<br>* X-Mist-Signature: HMAC_SHA1(secret, body) |
| `SingleEventPerMessage` | `*bool` | Optional | Some solutions may not be able to parse multiple events from a single message (e.g. IBM Qradar, DSM). When set to `true`, only a single event will be sent per message. this feature is only available on certain topics (see [List Webhook Topics](../../doc/controllers/constants-definitions.md#list-webhook-topics))<br><br>**Default**: `false` |
| `SiteId` | `*uuid.UUID` | Optional, Read-only | Unique identifier of a Mist site |
| `SplunkToken` | `models.Optional[string]` | Optional | Required if `type`=`splunk`. If splunk_token is not defined for a type Splunk webhook, it will not send, regardless if the webhook receiver is configured to accept it. |
| `Topics` | `[]string` | Optional | List of supported webhook topics available with the API Call [List Webhook Topics](../../doc/controllers/constants-definitions.md#list-webhook-topics) |
| `Type` | [`*models.WebhookTypeEnum`](../../doc/models/webhook-type-enum.md) | Optional | enum: `aws-sns`, `google-pubsub`, `http-post`, `oauth2`, `splunk`<br><br>**Default**: `"http-post"` |
| `Url` | `*string` | Optional | Destination URL that receives webhook deliveries |
| `VerifyCert` | `*bool` | Optional | When url uses HTTPS, whether to verify the certificate<br><br>**Default**: `true` |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
    "github.com/google/uuid"
)

func main() {
    webhook := models.Webhook{
        AssetfilterIds:        []uuid.UUID{
            uuid.MustParse("00001203-0000-0000-0000-000000000000"),
            uuid.MustParse("00001204-0000-0000-0000-000000000000"),
        },
        DefaultAction:         models.ToPointer(models.WebhookActionEnum_PERMIT),
        Enabled:               models.ToPointer(true),
        Headers:               models.NewOptional(models.ToPointer(map[string]string{
            "x-custom-1": "your_custom_header_value1",
            "x-custom-2": "your_custom_header_value2",
        })),
        Id:                    models.ToPointer(uuid.MustParse("53f10664-3ce8-4c27-b382-0ef66432349f")),
        OrgId:                 models.ToPointer(uuid.MustParse("a97c1b22-a4e9-411e-9bfd-d8695a0f9e61")),
        Rules:                 map[string][]models.WebhookRule{
            "device-events": map[string][]models.WebhookRule{
                "": nil,
                "": nil,
            },
        },
        SingleEventPerMessage: models.ToPointer(false),
        SiteId:                models.ToPointer(uuid.MustParse("441a1214-6928-442a-8e92-e1d34b8ec6a6")),
        Type:                  models.ToPointer(models.WebhookTypeEnum_HTTPPOST),
        VerifyCert:            models.ToPointer(true),
        AdditionalProperties:  map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

