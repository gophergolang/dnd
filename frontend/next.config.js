/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  images: { unoptimized: true },
  trailingSlash: true,
  async rewrites() {
    return [
      { source: '/api/:path*', destination: 'http://localhost:8090/api/:path*' },
    ];
  },
};

module.exports = nextConfig;
