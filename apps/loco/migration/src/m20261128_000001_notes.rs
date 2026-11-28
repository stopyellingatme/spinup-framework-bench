use loco_rs::schema::*;
use sea_orm_migration::prelude::*;

#[derive(DeriveMigrationName)]
pub struct Migration;

#[async_trait::async_trait]
impl MigrationTrait for Migration {
    async fn up(&self, m: &SchemaManager) -> Result<(), DbErr> {
        // The form of `cargo loco generate scaffold notes title:text! body:text! user:references`.
        create_table(
            m,
            "notes",
            &[
                ("id", ColType::PkAuto),
                ("title", ColType::Text),
                ("body", ColType::Text),
            ],
            &[("user", "")],
        )
        .await?;
        // Benchmark change: the index on (user_id, id) of ADR 0042, section 8.6.
        m.create_index(
            Index::create()
                .name("notes_user_id_id_idx")
                .table(Alias::new("notes"))
                .col(Alias::new("user_id"))
                .col(Alias::new("id"))
                .unique()
                .to_owned(),
        )
        .await
    }

    async fn down(&self, m: &SchemaManager) -> Result<(), DbErr> {
        drop_table(m, "notes").await
    }
}
