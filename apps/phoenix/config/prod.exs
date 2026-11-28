import Config

# The benchmark uses plain HTTP with no proxy (ADR 0042, section 5).
# The generated `force_ssl` setting is removed, because it redirects
# every request from a host name that is not localhost to HTTPS.

# Do not print debug messages in production
config :logger, level: :warning

# Runtime production configuration, including reading
# of environment variables, is done on config/runtime.exs.
