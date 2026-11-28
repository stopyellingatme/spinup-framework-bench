defmodule BenchApp.Notes.Note do
  use Ecto.Schema

  schema "notes" do
    field :title, :string
    field :body, :string
    belongs_to :user, BenchApp.Accounts.User

    timestamps(type: :utc_datetime, inserted_at: :created_at)
  end
end
