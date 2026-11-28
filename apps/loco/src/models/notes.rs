use sea_orm::entity::prelude::*;

pub use super::_entities::notes::{ActiveModel, Column, Entity, Model};

pub type Notes = Entity;

#[async_trait::async_trait]
impl ActiveModelBehavior for ActiveModel {}
