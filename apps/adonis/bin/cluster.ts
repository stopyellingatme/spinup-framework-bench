/*
|--------------------------------------------------------------------------
| Process model of the framework benchmark (ADR 0042, section 19)
|--------------------------------------------------------------------------
|
| AdonisJS documents one process ("node bin/server.js"). It has no cluster
| recipe. With WEB_CONCURRENCY=1 (or unset), this file only imports
| bin/server.js, so the app runs as one process.
|
| With WEB_CONCURRENCY=N (N > 1), the primary process forks N workers with
| the Node cluster module. The scheduling policy is "none": the primary does
| not distribute the connections in round-robin order. The workers share
| the listen socket and the kernel gives each connection to one worker.
| This is a custom topology and the result row has a label for it.
|
| The file never reads the CPU count of the host.
|
*/

import cluster from 'node:cluster'

const workers = Number.parseInt(process.env.WEB_CONCURRENCY ?? '1', 10)

if (workers > 1 && cluster.isPrimary) {
  cluster.schedulingPolicy = cluster.SCHED_NONE
  let stopping = false

  for (let i = 0; i < workers; i++) {
    cluster.fork()
  }

  /**
   * The primary holds the shared listen handle, so it does not stop by itself.
   * It exits when the last worker has stopped. A worker that stops before a
   * SIGTERM stops the whole container with exit code 1.
   */
  cluster.on('exit', (worker, code, signal) => {
    if (!stopping) {
      console.error(`worker ${worker.process.pid} stopped (code ${code}, signal ${signal}), stopping the primary`)
      stopping = true
      process.exitCode = 1
      for (const w of Object.values(cluster.workers ?? {})) w?.process.kill('SIGTERM')
    }
    if (Object.keys(cluster.workers ?? {}).length === 0) process.exit()
  })

  const stop = () => {
    stopping = true
    for (const w of Object.values(cluster.workers ?? {})) w?.process.kill('SIGTERM')
  }
  process.on('SIGTERM', stop)
  process.on('SIGINT', stop)
} else {
  /**
   * bin/server.js stops the app on SIGTERM. A cluster worker also has the IPC
   * channel to the primary, which keeps the process alive, so the worker
   * closes that channel too.
   */
  if (cluster.isWorker) {
    process.on('SIGTERM', () => cluster.worker?.disconnect())
  }
  await import('./server.js')
}
