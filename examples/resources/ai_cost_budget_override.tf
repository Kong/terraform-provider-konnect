# An override changes the limit of a limit budget for a period of time. An
# override has one effect, and you set the block for that effect: `add`, `set`
# or `unlimited`. Changing `budget_id` replaces the override. Deleting the
# resource removes the override, and the budget limit applies again.
#
# Import with the budget id and the override id:
#   terraform import konnect_ai_cost_budget_override.extra_headroom '{"budget_id": "<budget-id>", "id": "<override-id>"}'
resource "konnect_ai_cost_budget" "team_models" {
  limit = {
    name    = "team-models-monthly"
    posture = "advisory"

    currency = "USD"
    value    = "5000"

    window = {
      interval    = "P1M"
      anchored_at = "2026-01-01T00:00:00+01:00[Europe/Budapest]"
    }

    scope = {
      filters = jsonencode([{ field = "provider", op = "eq", value = "openai" }])
    }
  }
}

# `add` raises the limit by an amount in each budget window. An empty
# `scope.filters` covers everyone in the budget, and a null `validity.ends_at`
# keeps the override until you remove it.
resource "konnect_ai_cost_budget_override" "extra_headroom" {
  budget_id = konnect_ai_cost_budget.team_models.id

  add = {
    reason = "Launch week needs more headroom"

    amount = {
      currency = "USD"
      value    = "1000"
    }

    scope = {
      filters = []
    }

    validity = {
      ends_at = null
    }

    labels = {
      owner = "finops"
    }
  }
}

# `set` raises the limit to a fixed value for a period. `starts_at` can be in
# the future, which schedules the override.
resource "konnect_ai_cost_budget_override" "quarter_end_limit" {
  budget_id = konnect_ai_cost_budget.team_models.id

  set = {
    reason = "Quarter end close"

    limit = {
      currency = "USD"
      value    = "9000"
    }

    scope = {
      filters = []
    }

    validity = {
      starts_at = "2030-03-25T00:00:00Z"
      ends_at   = "2030-04-02T00:00:00Z"
    }
  }
}

# `unlimited` lifts the limit for the requests the scope covers. This one covers
# a single group. A group reference is `principal/<uuid>`, `consumer_group/<uuid>`
# or `oidc/<group>`. A subject reference is `principal/<uuid>`, `consumer/<uuid>`
# or `oidc/<sub>`. A team reference is `principal/<uuid>`. Use `in` with a list
# of references to cover several.
resource "konnect_ai_cost_budget_override" "platform_team_unlimited" {
  budget_id = konnect_ai_cost_budget.team_models.id

  unlimited = {
    reason = "The platform team tests new models"

    scope = {
      filters = [
        {
          eq = {
            field = "group"
            op    = "eq"
            value = "consumer_group/7c9e6679-7425-40de-944b-e07fc1f90ae7"
          }
        }
      ]
    }

    validity = {
      ends_at = "2030-01-31T00:00:00Z"
    }
  }
}
