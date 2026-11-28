import type { HttpContext } from '@adonisjs/core/http'
import type { NextFn } from '@adonisjs/core/types/http'

/**
 * Answers GET /healthz before the router middleware. The router middleware
 * (session, shield, auth) runs on every route, and the database session store
 * reads the database on each request. This middleware runs after the default
 * server middleware of the starter kit, so the health route keeps that stack.
 */
export default class HealthzMiddleware {
  handle(ctx: HttpContext, next: NextFn) {
    if (ctx.request.method() === 'GET' && ctx.request.url() === '/healthz') {
      ctx.response.send('ok')
      return
    }
    return next()
  }
}
