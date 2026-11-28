//! The notes list of the benchmark.
//!
//! The form follows the `scaffold --api` controller template of loco-gen. The
//! benchmark changes are these:
//! - The handler takes `CurrentUser<users::Model>` (the session of the
//!   `auth_session` feature) in place of `auth::JWT`.
//! - The list has one `SELECT` with `LIMIT`. The scaffold uses
//!   `query::paginate`, which adds a `COUNT` query.
//! - `NOTES_DATA_PATH=raw` uses the `SeaORM` statement API with hand-written SQL.

use std::sync::OnceLock;

use loco_rs::prelude::*;
use sea_orm::{DbBackend, FromQueryResult, Statement};
use serde::Deserialize;

use crate::{
    dtos::notes::{NoteDto, NoteList},
    models::{
        _entities::notes::{Column, Entity},
        users,
    },
};

const DEFAULT_LIMIT: u64 = 50;
const MAX_LIMIT: u64 = 100;

const RAW_LIST: &str = "SELECT id, title, body, created_at, updated_at FROM notes \
                        WHERE user_id = $1 ORDER BY id LIMIT $2";

#[derive(Debug, Deserialize)]
pub struct ListParams {
    pub limit: Option<u64>,
}

fn raw_path() -> bool {
    static RAW: OnceLock<bool> = OnceLock::new();
    *RAW.get_or_init(|| std::env::var("NOTES_DATA_PATH").as_deref() == Ok("raw"))
}

#[debug_handler]
async fn list(
    CurrentUser(user): CurrentUser<users::Model>,
    State(ctx): State<AppContext>,
    Query(params): Query<ListParams>,
) -> Result<Response> {
    let limit = params.limit.unwrap_or(DEFAULT_LIMIT).clamp(1, MAX_LIMIT);
    let items: Vec<NoteDto> = if raw_path() {
        NoteDto::find_by_statement(Statement::from_sql_and_values(
            DbBackend::Postgres,
            RAW_LIST,
            [user.id.into(), i64::try_from(limit).unwrap_or(50).into()],
        ))
        .all(&ctx.db)
        .await?
    } else {
        Entity::find()
            .filter(Column::UserId.eq(user.id))
            .order_by_asc(Column::Id)
            .limit(limit)
            .all(&ctx.db)
            .await?
            .into_iter()
            .map(NoteDto::from)
            .collect()
    };
    format::json(NoteList { items })
}

pub fn routes() -> Routes {
    Routes::new().prefix("/api/notes").add("/", get(list))
}
