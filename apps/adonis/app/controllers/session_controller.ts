import User from '#models/user'
import { loginValidator } from '#validators/user'
import { benchSignupValidator } from '#validators/bench'
import type { HttpContext } from '@adonisjs/core/http'

/**
 * Sign-up and sign-in with the session guard "web" and the database session store.
 */
export default class SessionController {
  async signup({ request, response }: HttpContext) {
    const { email, password } = await request.validateUsing(benchSignupValidator)
    const user = await User.create({ email, password })
    response.status(201)
    return { user: { id: user.id, email: user.email } }
  }

  async login({ request, auth }: HttpContext) {
    const { email, password } = await request.validateUsing(loginValidator)
    const user = await User.verifyCredentials(email, password)
    await auth.use('web').login(user)
    return { user: { id: user.id, email: user.email } }
  }
}
