class User < ApplicationRecord
  has_secure_password
  include Argon2Password if ENV["PASSWORD_HASH"] == "argon2"
  has_many :sessions, dependent: :destroy
  has_many :notes

  normalizes :email_address, with: ->(e) { e.strip.downcase }
end
