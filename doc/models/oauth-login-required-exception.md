
# Oauth Login Required Exception

Returned when the OAuth2 authorization request is made by a user who is not authenticated

*This model accepts additional fields of type interface{}.*

## Structure

`OauthLoginRequiredException`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AuthorizeUrl` | `*string` | Optional | Authorization URL to resume once the user has logged in |
| `Error` | [`*models.ErrorEnum`](../../doc/models/error-enum.md) | Optional | Error code. enum: `login_required` |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
if err != nil {
    switch typedErr := err.(type) {
    case *errors.OauthLoginRequiredException:
        log.Fatalln(typedErr)
    default:
        log.Fatalln(err)
    }
}
```

