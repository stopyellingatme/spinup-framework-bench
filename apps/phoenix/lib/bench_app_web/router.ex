defmodule BenchAppWeb.Router do
  use BenchAppWeb, :router

  import BenchAppWeb.UserAuth

  pipeline :browser do
    plug :accepts, ["html"]
    plug :fetch_session
    plug :fetch_live_flash
    plug :put_root_layout, html: {BenchAppWeb.Layouts, :root}
    plug :protect_from_forgery
    plug :put_secure_browser_headers
    plug :fetch_current_scope_for_user
  end

  pipeline :api do
    plug :accepts, ["json"]
  end

  scope "/", BenchAppWeb do
    pipe_through :browser

    get "/", PageController, :home
  end

  # W1 of the benchmark: no session and no database call.
  scope "/", BenchAppWeb do
    get "/healthz", HealthController, :show
  end

  # The JSON API of the benchmark. It uses the session cookie of the browser
  # routes and the session token table of phx.gen.auth.
  pipeline :api_session do
    plug :fetch_session
    plug :fetch_current_scope_for_user
  end

  scope "/api", BenchAppWeb.Api do
    pipe_through [:api, :api_session]

    post "/auth/register", AuthController, :register
    post "/auth/login", AuthController, :login
  end

  scope "/api", BenchAppWeb.Api do
    pipe_through [:api, :api_session, :require_authenticated_api_user]

    get "/notes", NoteController, :index
  end

  ## Authentication routes

  scope "/", BenchAppWeb do
    pipe_through [:browser, :redirect_if_user_is_authenticated]

    get "/users/register", UserRegistrationController, :new
    post "/users/register", UserRegistrationController, :create
  end

  scope "/", BenchAppWeb do
    pipe_through [:browser, :require_authenticated_user]

    get "/users/settings", UserSettingsController, :edit
    put "/users/settings", UserSettingsController, :update
    get "/users/settings/confirm-email/:token", UserSettingsController, :confirm_email
  end

  scope "/", BenchAppWeb do
    pipe_through [:browser]

    get "/users/log-in", UserSessionController, :new
    get "/users/log-in/:token", UserSessionController, :confirm
    post "/users/log-in", UserSessionController, :create
    delete "/users/log-out", UserSessionController, :delete
  end
end
