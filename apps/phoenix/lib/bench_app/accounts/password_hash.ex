defmodule BenchApp.Accounts.PasswordHash do
  @moduledoc """
  The password hash of the benchmark app.

  The generator wrote calls to `Argon2` (`--hashing-lib argon2`). This module
  keeps those calls and adds the bcrypt default of `phx.gen.auth` for Table 2
  of W3 (ADR 0042, section 9.3). `PASSWORD_HASHER` selects the library at boot.
  The seed and the measured run must use the same value.
  """

  defp hasher, do: Application.get_env(:bench_app, :password_hasher, :argon2)

  def hash_pwd_salt(password) do
    case hasher() do
      :argon2 -> Argon2.hash_pwd_salt(password)
      :bcrypt -> Bcrypt.hash_pwd_salt(password)
    end
  end

  def verify_pass(password, hashed_password) do
    case hasher() do
      :argon2 -> Argon2.verify_pass(password, hashed_password)
      :bcrypt -> Bcrypt.verify_pass(password, hashed_password)
    end
  end

  def no_user_verify do
    case hasher() do
      :argon2 -> Argon2.no_user_verify()
      :bcrypt -> Bcrypt.no_user_verify()
    end
  end
end
