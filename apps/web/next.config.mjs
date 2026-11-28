/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  images: {
    unoptimized: true,
  },
  async rewrites() {
    const goApiBase = process.env.GO_API_BASE_URL || "http://127.0.0.1:8080";
    return [
      {
        source: "/api/v1/:path*",
        destination: `${goApiBase}/api/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;
