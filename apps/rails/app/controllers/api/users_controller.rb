# The JSON sign-up. The JSON routes have no CSRF token, so the forgery check is off here.
module Api
  class UsersController < BaseController
    allow_unauthenticated_access only: :create
    skip_forgery_protection only: :create

    def create
      user = User.new(email_address: params[:email], password: params[:password])
      if user.save
        render json: { user: { id: user.id } }, status: :created
      else
        render json: { errors: user.errors.full_messages }, status: :unprocessable_entity
      end
    end
  end
end
