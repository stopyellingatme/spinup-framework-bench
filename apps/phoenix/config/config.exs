# This file is responsible for configuring your application
# and its dependencies with the aid of the Config module.
#
# This configuration file is loaded before any dependency and
# is restricted to this project.

# General application configuration
import Config

config :bench_app, :scopes,
  user: [
    default: true,
    module: BenchApp.Accounts.Scope,
    assign_key: :current_scope,
    access_path: [:user, :id],
    schema_key: :user_id,
    schema_type: :id,
    schema_table: :users,
    test_data_fixture: BenchApp.AccountsFixtures,
    test_setup_helper: :register_and_log_in_user
  ]

config :bench_app,
  ecto_repos: [BenchApp.Repo],
  generators: [timestamp_type: :utc_datetime]

# Configure the endpoint
config :bench_app, BenchAppWeb.Endpoint,
  url: [host: "localhost"],
  adapter: Bandit.PhoenixAdapter,
  render_errors: [
    formats: [html: BenchAppWeb.ErrorHTML, json: BenchAppWeb.ErrorJSON],
    layout: false
  ],
  pubsub_server: BenchApp.PubSub,
  live_view: [signing_salt: "kATnLTE6"]

# Configure LiveView
config :phoenix_live_view,
  # the attribute set on all root tags. Used for Phoenix.LiveView.ColocatedCSS.
  root_tag_attribute: "phx-r"

# Configure Elixir's Logger
config :logger, :default_formatter,
  format: "$time $metadata[$level] $message\n",
  metadata: [:request_id]

# Argon2 parameters of Table 1 (ADR 0042, 9.3): argon2id, m=2^16 KiB, t=3, p=4.
# These are also the defaults of argon2_elixir 4. The benchmark writes them here
# so that a change of the library defaults cannot change the row.
config :argon2_elixir, t_cost: 3, m_cost: 16, parallelism: 4, argon2_type: 2

# Use Jason for JSON parsing in Phoenix
config :phoenix, :json_library, Jason

# Import environment specific config. This must remain at the bottom
# of this file so it overrides the configuration defined above.
import_config "#{config_env()}.exs"
