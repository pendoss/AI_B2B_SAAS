import { SLUG, wbUrl } from "../../../../../lib/links";

// «Купить на WB»: клик — в лог (nmId, блок), ответ — 302 на карточку WB с UTM.
// Адрес назначения строится на сервере из nmId (только цифры) — открытого редиректа нет.
export const dynamic = "force-dynamic";

const BLOCK = /^[a-z0-9_-]{1,32}$/;

export async function GET(req: Request, { params }: { params: Promise<{ slug: string; nmId: string }> }) {
  const { slug, nmId } = await params;
  if (!SLUG.test(slug) || !/^\d{1,15}$/.test(nmId)) return new Response("Not found", { status: 404 });
  const b = new URL(req.url).searchParams.get("b") ?? "";
  console.log(JSON.stringify({ msg: "buy_click", slug, nmId: Number(nmId), blockId: BLOCK.test(b) ? b : "" }));
  return new Response(null, { status: 302, headers: { Location: wbUrl(Number(nmId), slug), "Cache-Control": "no-store" } });
}
