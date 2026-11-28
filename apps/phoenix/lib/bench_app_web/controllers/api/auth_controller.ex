defmodule BenchAppWeb.Api.AuthController do
  @moduledoc """
  The JSON sign-up and sign-in of the benchmark.

  They call the functions that `phx.gen.auth` generates. The sign-in uses the
  same session code as the HTML sign-in (`UserAuth`), but it answers JSON.
  """
  use BenchAppWeb, :controller

  alias BenchApp.Accounts
  alias BenchAppWeb.UserAuth

  def register(conn, params) do
    case Accounts.register_user_with_password(Map.take(params, ["email", "password"])) do
      {:ok, user} ->
        conn |> put_status(:created) |> json(%{user: %{id: user.id, email: user.email}})

      {:error, changeset} ->
        errors = Ecto.Changeset.traverse_errors(changeset, fn {msg, _opts} -> msg end)
        conn |> put_status(:unprocessable_entity) |> json(%{errors: errors})
    end
  end

  def login(conn, %{"email" => email, "password" => password})
      when is_binary(email) and is_binary(password) do
    if user = Accounts.get_user_by_email_and_password(email, password) do
      conn
      |> UserAuth.log_in_user_api(user)
      |> json(%{user: %{id: user.id, email: user.email}})
    else
      conn |> put_status(:unauthorized) |> json(%{error: "invalid email or password"})
    end
  end

  def login(conn, _params) do
    conn |> put_status(:bad_request) |> json(%{error: "email and password are required"})
  end
end
