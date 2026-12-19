import { SLUG } from "../../../../../lib/links";

// Свои картинки витрины (логотип, фон баннера): wbsite-api отдаёт их из хранилища только для
// опубликованной витрины. Имя — хеш содержимого, поэтому кэш навсегда. Ключ хранилища строит API.
const FILE = /^[0-9a-f]{64}\.(png|jpg|webp)$/;

export async function GET(_req: Request, { params }: { params: Promise<{ slug: string; file: string }> }) {
  const { slug, file } = await params;
  if (!SLUG.test(slug) || !FILE.test(file)) return new Response("Not found", { status: 404 });
  const api = process.env.SVC_WBSITE_API_URL ?? "http://localhost:8080";
  const res = await fetch(`${api}/public/v1/sites/${slug}/media/${file}`, { cache: "no-store" });
  if (!res.ok) return new Response("Not found", { status: res.status === 404 ? 404 : 502 });
  return new Response(res.body, {
    headers: {
      "Content-Type": res.headers.get("Content-Type") ?? "application/octet-stream",
      "Cache-Control": "public, max-age=31536000, immutable",
      "X-Content-Type-Options": "nosniff",
    },
  });
}
