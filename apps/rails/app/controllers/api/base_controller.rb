# The base of the JSON routes. It keeps the stack of ApplicationController
# (the Authentication concern, allow_browser, and the forgery protection).
module Api
  class BaseController < ApplicationController
    private
      # A JSON client gets 401, not the redirect to the sign-in page.
      def request_authentication
        head :unauthorized
      end
  end
end
