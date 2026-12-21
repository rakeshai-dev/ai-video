/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  images: {
    unoptimized: true,
  },
  experimental: {
    proxyTimeout: 300_000, // 5 minutes for large YouTube Shorts & Instagram Reels uploads
  },
  async rewrites() {
    const goApiBase = process.env.GO_API_BASE_URL || "http://127.0.0.1:8080";
    return [
      {
        source: "/api/v1/:path*",
        destination: `${goApiBase}/api/v1/:path*`,
      },
      {
        source: "/mcp",
        destination: `${goApiBase}/mcp`,
      },
      {
        source: "/mcp/:path*",
        destination: `${goApiBase}/mcp/:path*`,
      },
    ];
  },
};

export default nextConfig;
