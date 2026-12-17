
# Site Mxtunnel Ap Subnets

List of subnets where we allow AP to establish Mist Tunnels from. Also accepts an empty string when the Mist UI leaves the field unset (it writes "" instead of null).

## Class Name

`SiteMxtunnelApSubnets`

## Cases

| Type | Factory Method |
|  --- | --- |
| `[]string` | models.SiteMxtunnelApSubnetsContainer.FromArrayOfString([]string arrayOfString) |
| `string` | models.SiteMxtunnelApSubnetsContainer.FromString(string mString) |

## []string

### Initialization Code

#### Example

```go
value := models.SiteMxtunnelApSubnetsContainer.FromArrayOfString([]string{
    "String1",
})
```

## string

### Initialization Code

#### Example

```go
value := models.SiteMxtunnelApSubnetsContainer.FromString("String0")
```

