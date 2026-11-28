import env from '#start/env'
import app from '@adonisjs/core/services/app'
import { defineConfig } from '@adonisjs/lucid'
import pg from 'pg'

/**
 * node-postgres returns int8 (bigint) values as strings. The notes table has a
 * bigint id, so the parser makes a JavaScript number of it.
 * See https://node-postgres.com/features/types
 */
pg.types.setTypeParser(pg.types.builtins.INT8, (value: string) => Number.parseInt(value, 10))

/**
 * The pool keeps the knex defaults (min 2, max 10) when DB_POOL_MAX is not set.
 */
const poolMax = env.get('DB_POOL_MAX')

const dbConfig = defineConfig({
  /**
   * Default connection used for all queries.
   */
  connection: 'pg',

  connections: {
    pg: {
      client: 'pg',
      connection: {
        connectionString: env.get('DATABASE_URL'),
      },
      ...(poolMax !== undefined ? { pool: { max: poolMax } } : {}),
      migrations: {
        naturalSort: true,
        paths: ['database/migrations'],
      },
      schemaGeneration: {
        enabled: true,
        rulesPaths: ['./database/schema_rules.js'],
      },
      debug: app.inDev,
    },
  },
})

export default dbConfig
