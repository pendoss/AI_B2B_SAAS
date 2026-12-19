/** @type {import('next').NextConfig} */
const nextConfig = {
  output: "standalone",       // engine = "node", output = "standalone" в app.toml
  poweredByHeader: false,
  reactStrictMode: true,
};

export default nextConfig;
