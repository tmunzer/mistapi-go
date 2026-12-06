
# Response Device Gbp Tag Invalid Exception

Returned when a GBP tag add/remove batch contains invalid entries. Nothing is sent to the switch

*This model accepts additional fields of type interface{}.*

## Structure

`ResponseDeviceGbpTagInvalidException`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Detail` | `*string` | Optional | Summary of the validation failure |
| `Invalid` | `map[string]string` | Optional | Every invalid entry, keyed by the MAC as sent, with the reason |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
if err != nil {
    switch typedErr := err.(type) {
    case *errors.ResponseDeviceGbpTagInvalidException:
        log.Fatalln(typedErr)
    default:
        log.Fatalln(err)
    }
}
```

