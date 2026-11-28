/*
|--------------------------------------------------------------------------
| Routes file
|--------------------------------------------------------------------------
|
| The routes file is used for defining the HTTP routes.
|
*/

import { middleware } from '#start/kernel'
import router from '@adonisjs/core/services/router'
import { controllers } from '#generated/controllers'

router.get('/', () => {
  return { hello: 'world' }
})

router
  .group(() => {
    router
      .group(() => {
        router.post('signup', [controllers.NewAccount, 'store'])
        router.post('login', [controllers.AccessTokens, 'store'])
      })
      .prefix('auth')
      .as('auth')

    router
      .group(() => {
        router.get('profile', [controllers.Profile, 'show'])
        router.post('logout', [controllers.AccessTokens, 'destroy'])
      })
      .prefix('account')
      .as('profile')
      .use(middleware.auth())
  })
  .prefix('/api/v1')

/**
 * The routes of the framework benchmark (ADR 0042, section 9).
 * GET /healthz is answered by the healthz server middleware (start/kernel.ts).
 */
router
  .group(() => {
    router.post('auth/register', [controllers.Session, 'signup'])
    router.post('auth/login', [controllers.Session, 'login'])
    router.get('notes', [controllers.Notes, 'index']).use(middleware.auth())
  })
  .prefix('/api')
