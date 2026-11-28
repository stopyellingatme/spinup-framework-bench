use sea_orm::FromQueryResult;
use ts_rs::TS;

use loco_rs::prelude::DateTimeWithTimeZone;

/// The neutral note of the benchmark: the five fields of ADR 0042, section 9.2.
/// The form follows the `scaffold --api` DTO template of loco-gen.
/// `FromQueryResult` lets the raw SQL path decode into the same type.
#[derive(serde::Serialize, serde::Deserialize, TS, FromQueryResult)]
pub struct NoteDto {
    #[ts(type = "number")]
    pub id: i64,
    pub title: String,
    pub body: String,
    #[ts(type = "string")]
    pub created_at: DateTimeWithTimeZone,
    #[ts(type = "string")]
    pub updated_at: DateTimeWithTimeZone,
}

impl From<crate::models::_entities::notes::Model> for NoteDto {
    fn from(m: crate::models::_entities::notes::Model) -> Self {
        Self {
            id: m.id,
            title: m.title,
            body: m.body,
            created_at: m.created_at,
            updated_at: m.updated_at,
        }
    }
}

/// Benchmark change: the list answer is `{"items": [...]}` with no count.
/// The scaffold answers `Page`, which needs a `COUNT` query.
#[derive(serde::Serialize, serde::Deserialize, TS)]
pub struct NoteList {
    pub items: Vec<NoteDto>,
}
