// The Worker in front of the static site. Cloudflare serves every file in build/ before this runs; the Worker
// answers only what no file matches: /health (the deployed commit, read from build.txt) and everything else
// handed back to the assets binding, which serves 404.html with a 404.
interface Env {
  ASSETS: { fetch(input: Request | URL): Promise<Response> };
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname === '/health') {
      const build = await env.ASSETS.fetch(new URL('/build.txt', url));
      const commit = build.ok ? (await build.text()).trim() : '';
      if (!commit) console.error(JSON.stringify({ event: 'health_no_build_txt', status: build.status }));
      return Response.json({ ok: Boolean(commit), build_commit: commit }, { status: commit ? 200 : 500, headers: { 'Cache-Control': 'no-store' } });
    }
    return env.ASSETS.fetch(request);
  }
};
