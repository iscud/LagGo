import { defineConfig } from 'vite'

const csp = [
  "default-src 'self'", "script-src 'self'", "style-src 'self' 'unsafe-inline'", "img-src 'self' data:",
  "connect-src 'self'", "frame-src 'none'", "object-src 'none'", "base-uri 'none'", "form-action 'none'",
].join('; ')

export default defineConfig({
  build: { outDir: 'dist', emptyOutDir: true, target: 'chrome110' },
  server: { host: '127.0.0.1', port: 5199, strictPort: true, watch: { ignored: ['**/internal/**', '**/build/**'] } },
  plugins: [{
    name: 'csp',
    apply: 'build',
    transformIndexHtml: () => [{ tag: 'meta', attrs: { 'http-equiv': 'Content-Security-Policy', content: csp }, injectTo: 'head-prepend' }],
  }],
})
