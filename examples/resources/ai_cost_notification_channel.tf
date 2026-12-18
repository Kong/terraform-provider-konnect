# Notification channels are the destinations that budget alerts go to. A channel
# is an email channel, a Slack channel or a Konnect webhook channel, never more
# than one.
resource "konnect_ai_cost_notification_channel" "email" {
  email = {
    name = "finops-email"

    recipients = [
      "finops@example.com",
      "platform-leads@example.com",
    ]

    labels = {
      team = "finops"
    }
  }
}

resource "konnect_ai_cost_notification_channel" "slack" {
  slack = {
    name = "finops-slack"

    # Create this incoming webhook in your own Slack workspace. The API
    # returns the URL with its token replaced by `…`, so Terraform keeps the
    # configured value in state.
    webhook_url = "https://hooks.slack.com/services/T0000000/B0000000/XXXXXXXXXXXXXXXXXXXXXXXX"
  }
}

# A Konnect webhook channel sends alerts through a Konnect Notification Hub
# destination. destination_id cannot change after the channel exists.
resource "konnect_ai_cost_notification_channel" "webhook" {
  konnect_webhook = {
    name           = "finops-webhook"
    destination_id = "b441a92d-c56e-4193-bc56-8b0ee8c9a313"
  }
}
