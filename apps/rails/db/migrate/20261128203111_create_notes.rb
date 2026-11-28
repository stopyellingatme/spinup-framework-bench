# The notes table of ADR 0042, section 8.6: a bigint identity key,
# timestamptz columns, and an index on (user_id, id).
class CreateNotes < ActiveRecord::Migration[8.1]
  def change
    create_table :notes, id: false do |t|
      t.column :id, "bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY"
      t.bigint :user_id, null: false
      t.text :title, null: false
      t.text :body, null: false
      t.timestamptz :created_at, null: false
      t.timestamptz :updated_at, null: false
    end
    add_index :notes, [ :user_id, :id ], unique: true
  end
end
