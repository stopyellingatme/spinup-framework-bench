defmodule BenchAppWeb.UserSessionHTML do
  use BenchAppWeb, :html

  embed_templates "user_session_html/*"

  defp local_mail_adapter? do
    Application.get_env(:bench_app, BenchApp.Mailer)[:adapter] == Swoosh.Adapters.Local
  end
end
