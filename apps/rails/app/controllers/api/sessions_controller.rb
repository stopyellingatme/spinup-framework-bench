# The JSON sign-in. It uses the generated Authentication concern:
# User.authenticate_by (bcrypt) and a database session with a signed cookie.
module Api
  class SessionsController < BaseController
    allow_unauthenticated_access only: :create
    skip_forgery_protection only: :create
    # The generated sessions controller has this rate limit. AUTH_RATE_LIMIT=off removes it for the seed and W3.
    unless ENV["AUTH_RATE_LIMIT"] == "off"
      rate_limit to: 10, within: 3.minutes, only: :create, with: -> { head :too_many_requests }
    end

    def create
      if user = User.authenticate_by(email_address: params[:email], password: params[:password])
        start_new_session_for user
        render json: { user: { id: user.id } }
      else
        head :unauthorized
      end
    end
  end
end
