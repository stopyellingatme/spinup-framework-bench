import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // The two keys below come from create-next-app 16.4.6.
  cacheComponents: true,
  partialPrefetching: true,
  // The benchmark settings: the standalone server and no response compression (ADR 0042, section 10).
  output: "standalone",
  compress: false,
  // NEXT_BUILD_CPUS limits the build workers on the shared build machine. It has no effect at run time.
  ...(process.env.NEXT_BUILD_CPUS ? { experimental: { cpus: Number(process.env.NEXT_BUILD_CPUS) } } : {}),
};

export default nextConfig;
