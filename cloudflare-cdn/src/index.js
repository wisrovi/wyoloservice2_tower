import versionManifest from "../version.json";

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/version.json") {
      return new Response(JSON.stringify(versionManifest, null, 2), {
        headers: {
          "content-type": "application/json; charset=utf-8",
          "cache-control": "public, max-age=60"
        }
      });
    }
    return env.ASSETS.fetch(request);
  }
};
