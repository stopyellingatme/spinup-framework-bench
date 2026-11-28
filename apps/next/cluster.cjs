// The process wrapper of the benchmark (ADR 0042, section 19, custom topology).
// WEB_CONCURRENCY=1 (or unset): the Next.js standalone server runs in this process, with no cluster.
// WEB_CONCURRENCY=N > 1: the primary forks N workers with the cluster module and the policy "none".
// The kernel then gives each new connection to one worker. No proxy is in front.
const cluster = require("node:cluster");

const workers = Number.parseInt(process.env.WEB_CONCURRENCY || "1", 10);

if (!(workers > 1)) {
  require("./server.js");
} else if (cluster.isPrimary) {
  cluster.schedulingPolicy = cluster.SCHED_NONE;
  for (let i = 0; i < workers; i++) cluster.fork();
  // If a worker stops, stop the container. The benchmark must not run with fewer workers.
  cluster.on("exit", (w, code, signal) => {
    console.error(`worker ${w.process.pid} stopped (code ${code}, signal ${signal})`);
    process.exit(1);
  });
  for (const s of ["SIGTERM", "SIGINT"]) {
    process.on(s, () => {
      cluster.removeAllListeners("exit");
      for (const w of Object.values(cluster.workers)) w.process.kill(s);
      process.exit(0);
    });
  }
} else {
  require("./server.js");
}
