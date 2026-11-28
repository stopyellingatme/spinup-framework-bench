// W1: a small answer with no session and no database call.
// cacheComponents (the create-next-app default) does not allow `export const dynamic`.
// connection() marks the route as dynamic, so the build does not prerender the answer.
import { connection } from "next/server";

export async function GET() {
  await connection();
  return Response.json({ status: "ok" });
}
