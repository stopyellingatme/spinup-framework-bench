defmodule BenchAppWeb.HealthController do
  use BenchAppWeb, :controller

  # W1 of ADR 0042: no session, no database call, a small body.
  def show(conn, _params), do: text(conn, "ok")
end
