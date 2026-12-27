export default {
  experimental: { goRoutes: true },
  poweredByHeader: false,
  skipTrailingSlashRedirect: true,
  async rewrites() {
    return [{ source: '/:wp_path(.+)', destination: '/?__wp_path=:wp_path' }]
  },
}
