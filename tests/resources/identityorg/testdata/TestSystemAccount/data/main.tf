resource "konnect_system_account" "test" {
  name        = "TFAcceptanceSystemAccountDataName"
  description = "System account created for the data source acceptance test."
}

data "konnect_system_account" "my_systemaccount" {
  filter = {
    name = {
      eq = konnect_system_account.test.name
    }
  }
}

data "konnect_system_account_list" "my_systemaccountlist" {
  filter = {
    name = {
      eq = konnect_system_account.test.name
    }
  }
}

output "system_account_id" {
  value = data.konnect_system_account.my_systemaccount.id
}

output "system_accounts" {
  value = data.konnect_system_account_list.my_systemaccountlist
}
