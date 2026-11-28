import { NoteSchema } from '#database/schema'
import { column } from '@adonisjs/lucid/orm'
import type { DateTime } from 'luxon'

/**
 * Lucid serializes a column with the name strategy of the model. The default
 * (CamelCaseNamingStrategy) gives "createdAt". The neutral W2 shape needs
 * "created_at", so the two date columns set "serializeAs".
 * See https://lucid.adonisjs.com/docs/serializing-models
 */
export default class Note extends NoteSchema {
  @column.dateTime({ autoCreate: true, serializeAs: 'created_at' })
  declare createdAt: DateTime

  @column.dateTime({ autoCreate: true, autoUpdate: true, serializeAs: 'updated_at' })
  declare updatedAt: DateTime
}
