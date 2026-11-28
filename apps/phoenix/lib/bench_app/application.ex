defmodule BenchApp.Application do
  # See https://elixir.hexdocs.pm/Application.html
  # for more information on OTP Applications
  @moduledoc false

  use Application

  @impl true
  def start(_type, _args) do
    # The benchmark records the scheduler counts (ADR 0042, section 19).
    # The line goes to stdout, so the log level does not hide it.
    IO.puts(
      "fwbench: schedulers_online=#{:erlang.system_info(:schedulers_online)} " <>
        "schedulers=#{:erlang.system_info(:schedulers)} " <>
        "dirty_cpu_schedulers_online=#{:erlang.system_info(:dirty_cpu_schedulers_online)} " <>
        "dirty_io_schedulers=#{:erlang.system_info(:dirty_io_schedulers)} " <>
        "logical_processors_available=#{inspect(:erlang.system_info(:logical_processors_available))} " <>
        "cpu_quota=#{inspect(:erlang.system_info(:cpu_quota))}"
    )

    children = [
      BenchAppWeb.Telemetry,
      BenchApp.Repo,
      {DNSCluster, query: Application.get_env(:bench_app, :dns_cluster_query) || :ignore},
      {Phoenix.PubSub, name: BenchApp.PubSub},
      # Start a worker by calling: BenchApp.Worker.start_link(arg)
      # {BenchApp.Worker, arg},
      # Start to serve requests, typically the last entry
      BenchAppWeb.Endpoint
    ]

    # See https://elixir.hexdocs.pm/Supervisor.html
    # for other strategies and supported options
    opts = [strategy: :one_for_one, name: BenchApp.Supervisor]
    Supervisor.start_link(children, opts)
  end

  # Tell Phoenix to update the endpoint configuration
  # whenever the application is updated.
  @impl true
  def config_change(changed, _new, removed) do
    BenchAppWeb.Endpoint.config_change(changed, removed)
    :ok
  end
end
