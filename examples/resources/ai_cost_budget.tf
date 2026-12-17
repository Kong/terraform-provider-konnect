# A limit budget caps spend per window for the usage its scope selects.
# `posture` is `advisory` because a write rejects `enforce` today.
resource "konnect_ai_cost_budget" "team_models" {
  limit = {
    name     = "team-models-monthly"
    priority = 10
    posture  = "advisory"

    currency = "USD"
    value    = "5000"

    window = {
      interval    = "P1M"
      anchored_at = "2026-01-01T00:00:00+01:00[Europe/Budapest]"
    }

    scope = {
      # One derived budget per model in the openai provider.
      each = "model"

      filters = jsonencode([
        { field = "provider", op = "eq", value = "openai" },
        { field = "tags.cost_center", op = "in", value = ["platform", "ml"] },
      ])
    }

    labels = {
      owner = "finops"
    }
  }
}

# A budget for each person. Only a budget for a person or a team can send
# alerts to the person or to their managers (see the notification rule example).
resource "konnect_ai_cost_budget" "per_user" {
  limit = {
    name     = "per-user-monthly"
    priority = 20
    posture  = "advisory"

    currency = "USD"
    value    = "200"

    window = {
      interval    = "P1M"
      anchored_at = "2026-01-01T00:00:00+01:00[Europe/Budapest]"
    }

    scope = {
      each    = "subject"
      filters = jsonencode([{ field = "provider", op = "eq", value = "openai" }])
    }
  }
}

# An exemption takes `validity` instead of `limit`, `window` and `posture`.
resource "konnect_ai_cost_budget" "free_tier" {
  exempt = {
    name     = "free-tier-exemption"
    priority = 100

    scope = {
      each    = null
      filters = jsonencode([{ field = "tags.tier", op = "eq", value = "free" }])
    }

    validity = {
      starts_at = "2026-01-01T00:00:00Z"
      ends_at   = "2026-12-31T23:59:59Z"
    }
  }
}
