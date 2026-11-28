// The database pool and the Drizzle client. One pool for each Node process.
import { Pool } from "pg";
import { drizzle } from "drizzle-orm/node-postgres";
import * as schema from "@/db/schema";

// DATABASE_POOL_MAX sets the pool size. Without it, node-postgres uses its default of 10.
const max = Number(process.env.DATABASE_POOL_MAX) || undefined;

export const pool = new Pool({
  connectionString: process.env.DATABASE_URL,
  ...(max ? { max } : {}),
});

export const db = drizzle(pool, { schema });
