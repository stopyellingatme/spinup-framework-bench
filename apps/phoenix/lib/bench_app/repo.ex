defmodule BenchApp.Repo do
  use Ecto.Repo,
    otp_app: :bench_app,
    adapter: Ecto.Adapters.Postgres
end
