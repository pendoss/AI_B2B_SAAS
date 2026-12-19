// Лёгкая проба для [service.health]: корень может ходить в API, проба — нет.
export const dynamic = "force-static";

export function GET() {
  return new Response("ok", { headers: { "content-type": "text/plain" } });
}
