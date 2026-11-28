// The process wrapper of the benchmark (ADR 0042, section 19, custom topology).
// WEB_CONCURRENCY=1 (or unset): the Next.js standalone server runs in this process, with no cluster.
// WEB_CONCURRENCY=N > 1: the primary forks N workers with the cluster module and its default policy.
// On Linux the default is round robin (SCHED_RR): the primary accepts each new connection and gives it
// to the next worker. The wrapper does not set NODE_CLUSTER_SCHED_POLICY. No proxy is in front.
const cluster = require("node:cluster");

const workers = Number.parseInt(process.env.WEB_CONCURRENCY || "1", 10);

if (!(workers > 1)) {
  require("./server.js");
} else if (cluster.isPrimary) {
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
