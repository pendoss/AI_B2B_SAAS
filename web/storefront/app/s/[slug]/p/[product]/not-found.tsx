import s from "../../missing.module.css";

// Товара нет в опубликованной версии (скрыт, снят с продажи или витрина снята).
export default function ProductUnavailable() {
  return (
    <div className={s.missing}>
      <h1>Товар недоступен</h1>
      <p>Этого товара больше нет на витрине.</p>
    </div>
  );
}
