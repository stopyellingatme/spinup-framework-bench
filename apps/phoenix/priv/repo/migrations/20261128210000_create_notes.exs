defmodule BenchApp.Repo.Migrations.CreateNotes do
  use Ecto.Migration

  # The table of ADR 0042, section 8.6: a bigint identity key, timestamptz
  # columns, and one index on (user_id, id).
  def change do
    create table(:notes, primary_key: false) do
      add :id, :identity, primary_key: true
      add :user_id, references(:users, on_delete: :delete_all), null: false
      add :title, :text, null: false
      add :body, :text, null: false

      timestamps(type: :timestamptz, inserted_at: :created_at)
    end

    create unique_index(:notes, [:user_id, :id], name: :notes_user_id_id_idx)
  end
end
