
# O Auth Provider Exception

OAuth 2 Authorization endpoint exception.

*This model accepts additional fields of type interface{}.*

## Structure

`OAuthProviderException`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Error` | [`models.OAuthProviderErrorEnum`](../../doc/models/o-auth-provider-error-enum.md) | Required | Gets or sets error code. |
| `ErrorDescription` | `*string` | Optional | Gets or sets human-readable text providing additional information on error.<br>Used to assist the client developer in understanding the error that occurred. |
| `ErrorUri` | `*string` | Optional | Gets or sets a URI identifying a human-readable web page with information about the error, used to provide the client developer with additional information about the error. |
| `AdditionalProperties` | `map[string]*interface{}` | Optional | - |

## Example

```go
if err != nil {
    switch typedErr := err.(type) {
    case *errors.OAuthProviderException:
        log.Fatalln(typedErr)
    default:
        log.Fatalln(err)
    }
}
```

