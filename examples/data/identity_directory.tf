data "konnect_identity_directory" "existing" {
  name = "default"
}

output "directory_id" {
  value = data.konnect_identity_directory.existing.id
}
