defmodule BenchApp.Notes do
  @moduledoc """
  The notes context. It reads the notes of the user in the scope.
  """

  import Ecto.Query, warn: false

  alias BenchApp.Accounts.Scope
  alias BenchApp.Notes.Note
  alias BenchApp.Repo

  @doc """
  Returns the first `limit` notes of the scope user in `id` order.

  `NOTES_DATA_PATH=raw` selects the raw SQL row of ADR 0042 (section 10,
  item 6). It runs the same query through `Ecto.Adapters.SQL.query/4`.
  """
  def list_notes(%Scope{user: user}, limit) do
    case Application.get_env(:bench_app, :notes_data_path, :ecto) do
      :ecto -> list_notes_ecto(user.id, limit)
      :raw -> list_notes_raw(user.id, limit)
    end
  end

  defp list_notes_ecto(user_id, limit) do
    Note
    |> where([n], n.user_id == ^user_id)
    |> order_by([n], asc: n.id)
    |> limit(^limit)
    |> Repo.all()
  end

  @raw_sql """
  SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2
  """

  defp list_notes_raw(user_id, limit) do
    %{rows: rows} = Ecto.Adapters.SQL.query!(Repo, @raw_sql, [user_id, limit])

    for [id, title, body, created_at, updated_at] <- rows do
      %{id: id, title: title, body: body, created_at: created_at, updated_at: updated_at}
    end
  end
end
