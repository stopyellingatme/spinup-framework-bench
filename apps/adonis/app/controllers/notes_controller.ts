import Note from '#models/note'
import env from '#start/env'
import db from '@adonisjs/lucid/services/db'
import type { HttpContext } from '@adonisjs/core/http'

const dataPath = env.get('NOTES_DATA_PATH', 'lucid')

function readLimit(value: unknown): number {
  const n = Number.parseInt(String(value ?? '50'), 10)
  if (Number.isNaN(n)) return 50
  return Math.min(Math.max(n, 1), 100)
}

/**
 * The W2 list: the first notes of the session user in id order.
 * The headline row uses the Lucid model. NOTES_DATA_PATH=raw selects the
 * labelled raw SQL row on the same Lucid connection.
 */
export default class NotesController {
  async index({ auth, request }: HttpContext) {
    const user = auth.getUserOrFail()
    const limit = readLimit(request.qs().limit)

    if (dataPath === 'raw') {
      const result = await db.rawQuery(
        'select id, title, body, created_at, updated_at from notes where user_id = ? order by id limit ?',
        [user.id, limit]
      )
      return { items: result.rows }
    }

    const items = await Note.query()
      .select('id', 'title', 'body', 'created_at', 'updated_at')
      .where('user_id', user.id)
      .orderBy('id', 'asc')
      .limit(limit)
    return { items }
  }
}
