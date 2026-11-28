defmodule BenchAppWeb.Api.NoteController do
  use BenchAppWeb, :controller

  alias BenchApp.Notes

  def index(conn, params) do
    limit = parse_limit(params["limit"])
    notes = Notes.list_notes(conn.assigns.current_scope, limit)
    json(conn, %{items: Enum.map(notes, &data/1)})
  end

  defp data(note) do
    %{
      id: note.id,
      title: note.title,
      body: note.body,
      created_at: note.created_at,
      updated_at: note.updated_at
    }
  end

  # The limit defaults to 50 and stays in 1..100.
  defp parse_limit(nil), do: 50

  defp parse_limit(value) do
    case Integer.parse(value) do
      {n, ""} -> n |> max(1) |> min(100)
      _ -> 50
    end
  end
end
