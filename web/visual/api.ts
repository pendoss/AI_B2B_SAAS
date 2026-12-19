import { createServer, type IncomingMessage } from "node:http";
import { API, golden, picture, port, theme } from "./stand.ts";

// Ложный wbsite-api: один и тот же эталон отдаёт витрине (/public/v1) и кабинету (/v1).
// Какой — витрина говорит адресом /s/<эталон>-<запуск>, кабинет — заголовком x-golden.

const PAGE = "00000000-0000-7000-8000-00000000c001";

type Answer = object | Buffer | undefined;

function publicApi(path: string): Answer {
  const [, slug, rest] = /^\/sites\/([^/]+)(.*)$/.exec(path) ?? [];
  if (!slug) return;
  const name = slug.replace(/-[^-]+$/, "");
  const doc = golden(name);
  if (rest.startsWith("/media/")) return picture(rest);
  if (rest.startsWith("/products/")) return doc;
  return { schema: "wbsite.site/1", shop: { slug, title: "Север" }, theme: theme(name), catalog: doc, products: [] };
}

function adminApi(path: string, name: string): Answer {
  const doc = golden(name);
  const site = { slug: "sever", status: "draft" };
  if (path.startsWith("/media/")) return picture(path);
  switch (path) {
    case "/me":
      return { workspaceId: PAGE, shopName: "Север", token: { last4: "abcd", scopes: [], readOnly: true, sandbox: false, status: "active" }, site };
    case "/site": {
      const blocks = doc.blocks.map(({ data: _, ...block }) => block);
      const page = { id: PAGE, kind: doc.page.kind, path: doc.page.path, title: doc.page.title, updatedAt: "2026-12-01T00:00:00Z", blocks };
      return { ...site, id: PAGE, title: "Север", theme: theme(name), pages: [page] };
    }
    case `/site/pages/${PAGE}/preview`:
      return doc;
    case "/products":
    case "/site/versions":
    case "/sync/runs":
      return { items: [], total: 0 };
  }
}

export function answer(req: IncomingMessage): Answer {
  const { pathname } = new URL(req.url ?? "/", API);
  if (pathname.startsWith("/public/v1")) return publicApi(pathname.slice("/public/v1".length));
  return adminApi(pathname.replace(/^\/v1/, ""), String(req.headers["x-golden"]));
}

/** globalSetup Playwright: сервер живёт, пока идут тесты. */
export default async function start() {
  const server = createServer((req, res) => {
    const body = answer(req);
    const image = Buffer.isBuffer(body);
    res.writeHead(body ? 200 : 404, { "Content-Type": image ? "image/png" : "application/json" });
    res.end(image ? body : JSON.stringify(body ?? {}));
  });
  await new Promise<void>((ready) => server.listen(Number(port(API)), "127.0.0.1", ready));
  return () => server.close();
}
