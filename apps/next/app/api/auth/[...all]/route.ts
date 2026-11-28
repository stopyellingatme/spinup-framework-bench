// The Better Auth handler: /api/auth/sign-up/email, /api/auth/sign-in/email, and the other routes.
import { auth } from "@/lib/auth";
import { toNextJsHandler } from "better-auth/next-js";

export const { GET, POST } = toNextJsHandler(auth);
