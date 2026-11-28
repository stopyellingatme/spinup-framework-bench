import { BaseSchema } from '@adonisjs/lucid/schema'

/**
 * The neutral notes table of the framework benchmark (ADR 0042, section 8.6).
 * The id is a bigint identity column. The index on (user_id, id) serves the list query.
 */
export default class extends BaseSchema {
  protected tableName = 'notes'

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.specificType('id', 'bigint generated always as identity').primary()
      table.bigInteger('user_id').notNullable().references('id').inTable('users').onDelete('CASCADE')
      table.text('title').notNullable()
      table.text('body').notNullable()
      table.timestamp('created_at', { useTz: true }).notNullable()
      table.timestamp('updated_at', { useTz: true }).notNullable()
      table.unique(['user_id', 'id'], { indexName: 'notes_user_id_id_idx' })
    })
  }

  async down() {
    this.schema.dropTable(this.tableName)
  }
}
