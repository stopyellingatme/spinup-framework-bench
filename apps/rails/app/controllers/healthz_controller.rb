# W1: a plain answer with no database call. The route passes the default
# middleware and the ApplicationController stack. The Rails health route
# (/up) answers with a 73-byte HTML body, and W1 allows at most 64 bytes.
class HealthzController < ApplicationController
  allow_unauthenticated_access

  def show
    render plain: "ok"
  end
end
