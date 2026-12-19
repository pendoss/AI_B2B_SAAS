import s from "./banner.module.css";
import { imageSrc, LinkTo } from "./links";
import { cx, str } from "./props";
import type { BlockProps, Image, Link } from "./types";

const heights: Record<string, string | undefined> = { s: s.low, l: s.tall };

export function Banner({ block: { props, data }, ctx }: BlockProps) {
  const cta = props.cta as Link | undefined;
  const image = data.image as Image | undefined;
  // Фон — своя картинка продавца; текст поверх затемнён, чтобы читался (контраст).
  const bg = image ? { backgroundImage: `linear-gradient(#0008, #0008), url(${imageSrc(ctx, image)})` } : undefined;
  return (
    <section className={cx(s.banner, heights[str(props, "height")], image && s.withImage)} style={bg}>
      <h2>{str(props, "heading")}</h2>
      {str(props, "subheading") && <p>{str(props, "subheading")}</p>}
      {cta?.label && <LinkTo link={cta} ctx={ctx} className={s.cta} />}
    </section>
  );
}
