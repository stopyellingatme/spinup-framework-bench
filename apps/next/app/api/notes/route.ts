// W2: the first notes of the session user in id order.
import { NextRequest, NextResponse } from "next/server";
import { asc, eq } from "drizzle-orm";
import { auth } from "@/lib/auth";
import { db, pool } from "@/lib/db";
import { notes } from "@/db/schema";

// The route reads the request headers, so it is dynamic. cacheComponents does not allow `export const dynamic`.

// NOTES_DATA_PATH=raw selects the labelled raw SQL row (node-postgres with the same query).
const raw = process.env.NOTES_DATA_PATH === "raw";

const RAW_SQL =
  "SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2";

export async function GET(req: NextRequest) {
  const session = await auth.api.getSession({ headers: req.headers });
  if (!session) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }
  const n = Number.parseInt(req.nextUrl.searchParams.get("limit") ?? "50", 10);
  const limit = Number.isFinite(n) && n >= 1 && n <= 100 ? n : 50;
  const userId = Number(session.user.id);

  if (raw) {
    const r = await pool.query(RAW_SQL, [userId, limit]);
    // node-postgres returns bigint as a string. The contract needs an integer.
    const items = r.rows.map((row) => ({ ...row, id: Number(row.id) }));
    return NextResponse.json({ items });
  }

  const items = await db
    .select({
      id: notes.id,
      title: notes.title,
      body: notes.body,
      created_at: notes.createdAt,
      updated_at: notes.updatedAt,
    })
    .from(notes)
    .where(eq(notes.userId, userId))
    .orderBy(asc(notes.id))
    .limit(limit);
  return NextResponse.json({ items });
}
