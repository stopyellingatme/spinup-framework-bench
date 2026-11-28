defmodule BenchApp.Accounts.UserNotifier do
  @moduledoc """
  The email notices of `phx.gen.auth`.

  The app is generated with `--no-mailer`, so it has no Swoosh mailer. The
  benchmark never sends an email. These functions return the text of the
  notice and send nothing.
  """

  alias BenchApp.Accounts.User

  defp deliver(recipient, subject, body) do
    {:ok, %{to: recipient, subject: subject, text_body: body}}
  end

  def deliver_update_email_instructions(user, url) do
    deliver(user.email, "Update email instructions", "Change your email at #{url}")
  end

  def deliver_login_instructions(user, url) do
    case user do
      %User{confirmed_at: nil} ->
        deliver(user.email, "Confirmation instructions", "Confirm your account at #{url}")

      _ ->
        deliver(user.email, "Log in instructions", "Log in at #{url}")
    end
  end
end
