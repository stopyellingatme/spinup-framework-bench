defmodule BenchAppWeb.PageController do
  use BenchAppWeb, :controller

  def home(conn, _params) do
    render(conn, :home)
  end
end
