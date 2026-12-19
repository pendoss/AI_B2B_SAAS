import { bool, str } from "./props";
import { Paragraphs } from "./text";
import type { BlockProps } from "./types";

export function ProductDescription({ block: { props, data } }: BlockProps) {
  const body = <Paragraphs text={str(data, "text")} />;
  return (
    <section>
      <h2>Описание</h2>
      {bool(props, "collapsed", false) ? (
        <details>
          <summary>Читать полностью</summary>
          {body}
        </details>
      ) : (
        body
      )}
    </section>
  );
}
