
# Account Oauth Update

Account settings payload for updating a linked OAuth application account. Infoblox accounts use `api_key` and `cloud_name` (the account is identified by the path); other apps use `account_id` and their app-specific settings

## Class Name

`AccountOauthUpdate`

## Cases

| Type | Factory Method |
|  --- | --- |
| [`models.AccountOauthConfig`](../../../doc/models/account-oauth-config.md) | models.AccountOauthUpdateContainer.FromAccountOauthConfig(models.AccountOauthConfig accountOauthConfig) |
| [`models.AccountInfobloxUpdate`](../../../doc/models/account-infoblox-update.md) | models.AccountOauthUpdateContainer.FromAccountInfobloxUpdate(models.AccountInfobloxUpdate accountInfobloxUpdate) |

## models.AccountOauthConfig

### Initialization Code

#### Example

```go
value := models.AccountOauthUpdateContainer.FromAccountOauthConfig(models.AccountOauthConfig{
    AccountId:            "iojzXIJWEuiD73ZvydOfg",
    MaxDailyApiRequests:  models.ToPointer(5000),
})
```

## models.AccountInfobloxUpdate

### Initialization Code

#### Example

```go
value := models.AccountOauthUpdateContainer.FromAccountInfobloxUpdate(models.AccountInfobloxUpdate{
    ApiKey:               models.ToPointer("7825934ti32u2d389ue1092u128ye"),
    CloudName:            models.ToPointer(models.AccountInfobloxCloudNameEnum_US),
})
```

