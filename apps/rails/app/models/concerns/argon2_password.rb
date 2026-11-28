# The argon2id row of W3 Table 1 (ADR 0042, section 9.3): m=65536 KiB, t=3, p=4.
# PASSWORD_HASH=argon2 selects it. Rails 8.1 has_secure_password supports only bcrypt,
# so this concern replaces the two methods that hash and check the password.
# The validations, authenticate_by, and the sessions stay the ones of Rails.
require "argon2"

module Argon2Password
  extend ActiveSupport::Concern

  # The argon2 gem takes m_cost as a power of 2: 16 gives 2**16 KiB = 65536 KiB.
  PARAMS = { t_cost: 3, m_cost: 16, p_cost: 4, secret: nil }.freeze

  def password=(unencrypted)
    super
    self.password_digest = Argon2::Password.create(unencrypted, **PARAMS) if unencrypted.present?
  end

  def authenticate_password(unencrypted)
    Argon2::Password.verify_password(unencrypted.to_s, password_digest.to_s) && self
  rescue Argon2::ArgonHashFail
    false
  end
end
