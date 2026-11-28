Rails.application.routes.draw do
  resource :session
  resources :passwords, param: :token

  # The JSON routes of the benchmark (ADR 0042, sections 9.1 to 9.3).
  get "healthz" => "healthz#show"
  namespace :api, defaults: { format: :json } do
    post "auth/register" => "users#create"
    post "auth/login" => "sessions#create"
    get "notes" => "notes#index"
  end

  # Reveal health status on /up that returns 200 if the app boots with no exceptions, otherwise 500.
  get "up" => "rails/health#show", as: :rails_health_check
end
