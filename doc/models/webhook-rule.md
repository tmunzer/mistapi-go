
# Webhook Rule

Filtering rule that accepts or drops webhook messages of a topic

## Structure

`WebhookRule`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Action` | [`models.WebhookRuleActionEnum`](../../doc/models/webhook-rule-action-enum.md) | Required | enum: `accept`, `drop` |
| `Matching` | `map[string][]string` | Optional | Message matching criteria. Property key is the message field name and the value is the list of accepted values (e.g. matching field `type` to [`AP_DISCONNECTED`]) |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    webhookRule := models.WebhookRule{
        Action:               models.WebhookRuleActionEnum_ACCEPT,
        Matching:             map[string][]string{
            "type": map[string][]string{
                "": "",
            },
        },
    }

}
```

