import type { NextConfig } from "next";

// STATIC_EXPORT=1 + BASE_PATH=/growth-os builds the GitHub Pages deployment.
// Normal production builds (Docker/hosting) are unaffected.
const isStatic = process.env.STATIC_EXPORT === "1";
const basePath = process.env.BASE_PATH || "";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  ...(isStatic
    ? { output: "export" as const, trailingSlash: true, images: { unoptimized: true } }
    : {}),
  ...(basePath ? { basePath, assetPrefix: basePath } : {}),
};
export default nextConfig;
