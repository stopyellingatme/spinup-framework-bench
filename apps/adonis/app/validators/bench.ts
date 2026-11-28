import vine from '@vinejs/vine'

/**
 * The benchmark sign-up sends only an email and a password (ADR 0042, section 8.6).
 * The rules are the rules of the starter kit validators, without the
 * password confirmation and the full name.
 */
export const benchSignupValidator = vine.create({
  email: vine.string().email().maxLength(254).unique({ table: 'users', column: 'email' }),
  password: vine.string().minLength(8).maxLength(32),
})
