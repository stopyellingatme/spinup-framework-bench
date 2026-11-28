use loco_rs::cli;
use bench_loco::app::App;
use migration::Migrator;

#[tokio::main]
async fn main() -> loco_rs::Result<()> {
    // Benchmark change: print the worker count of the tokio runtime, so that the
    // harness can verify TOKIO_WORKER_THREADS inside the container (ADR 0042, section 10, item 4).
    eprintln!(
        "fwbench: tokio worker threads = {}",
        tokio::runtime::Handle::current().metrics().num_workers()
    );
    cli::main::<App, Migrator>().await
}
