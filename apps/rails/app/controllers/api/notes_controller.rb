# W2: the first notes of the session user in id order.
# The default path uses ActiveRecord and render json (the headline row).
# NOTES_DATA_PATH=raw selects the raw SQL row of ADR 0042, section 10.6: the same query on the pg driver.
module Api
  class NotesController < BaseController
    FIELDS = %i[ id title body created_at updated_at ].freeze
    RAW = ENV["NOTES_DATA_PATH"] == "raw"
    RAW_SQL = "SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id ASC LIMIT $2".freeze
    RAW_TYPES = PG::TypeMapByColumn.new([
      PG::TextDecoder::Integer.new, nil, nil,
      PG::TextDecoder::TimestampWithTimeZone.new, PG::TextDecoder::TimestampWithTimeZone.new
    ]).freeze

    def index
      limit = params.fetch(:limit, 50).to_i.clamp(1, 100)
      render json: { items: RAW ? raw_notes(Current.user.id, limit) : orm_notes(Current.user.id, limit) }
    end

    private
      def orm_notes(user_id, limit)
        Note.where(user_id: user_id).order(:id).limit(limit).as_json(only: FIELDS)
      end

      def raw_notes(user_id, limit)
        ActiveRecord::Base.with_connection do |c|
          result = c.raw_connection.exec_params(RAW_SQL, [ user_id, limit ])
          result.type_map = RAW_TYPES
          result.map do |r|
            { "id" => r["id"], "title" => r["title"], "body" => r["body"],
              "created_at" => r["created_at"].utc, "updated_at" => r["updated_at"].utc }
          end
        end
      end
  end
end
