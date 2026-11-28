// Better Auth with the Drizzle adapter. The session is a row in PostgreSQL.
import { betterAuth } from "better-auth";
import { drizzleAdapter } from "better-auth/adapters/drizzle";
import { hash, verify } from "@node-rs/argon2";
import { db } from "@/lib/db";
import * as schema from "@/db/schema";

// Table 1 of the benchmark: argon2id with the spinup parameters.
// PASSWORD_HASHER=default keeps the Better Auth default (scrypt) for Table 2.
const argon2 = process.env.PASSWORD_HASHER !== "default";
const ARGON2ID = 2; // Algorithm.Argon2id of @node-rs/argon2 (a const enum)

export const auth = betterAuth({
  database: drizzleAdapter(db, { provider: "pg", schema }),
  emailAndPassword: {
    enabled: true,
    ...(argon2
      ? {
          password: {
            hash: (password: string) =>
              hash(password, { algorithm: ARGON2ID, memoryCost: 65536, timeCost: 3, parallelism: 4 }),
            verify: ({ hash: h, password }: { hash: string; password: string }) => verify(h, password),
          },
        }
      : {}),
  },
  session: {
    // The default is off. The benchmark keeps it off, so each request reads the session row.
    cookieCache: { enabled: false },
  },
  advanced: {
    // The notes table keys the user with a bigint, so the user id is a serial integer.
    database: { generateId: "serial" },
  },
  // The rate limit is on in production by default. AUTH_RATE_LIMIT=off turns it off for the seed.
  ...(process.env.AUTH_RATE_LIMIT === "off" ? { rateLimit: { enabled: false } } : {}),
});
