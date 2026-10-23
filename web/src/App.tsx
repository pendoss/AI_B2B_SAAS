import { useState } from "react";
import { apply } from "./calc";

const KEYS = [
  ["7", "8", "9", "/"],
  ["4", "5", "6", "*"],
  ["1", "2", "3", "-"],
  ["0", ".", "=", "+"],
];

export function App() {
  const [acc, setAcc] = useState<number | null>(null);
  const [op, setOp] = useState<string | null>(null);
  const [cur, setCur] = useState("0");

  function press(k: string) {
    if (k >= "0" && k <= "9") {
      setCur((c) => (c === "0" ? k : c + k));
    } else if (k === ".") {
      setCur((c) => (c.includes(".") ? c : c + "."));
    } else if (k === "=") {
      if (op !== null && acc !== null) {
        setCur(String(apply(acc, op, parseFloat(cur))));
        setAcc(null);
        setOp(null);
      }
    } else {
      setAcc(acc === null ? parseFloat(cur) : apply(acc, op ?? "+", parseFloat(cur)));
      setOp(k);
      setCur("0");
    }
  }

  return (
    <main style={{ fontFamily: "system-ui", maxWidth: 280, margin: "40px auto" }}>
      <h1 style={{ fontSize: 18 }}>ai-b2b-saas-web</h1>
      <div
        style={{
          background: "#111",
          color: "#0f0",
          padding: 12,
          textAlign: "right",
          fontSize: 24,
          borderRadius: 6,
          marginBottom: 8,
        }}
      >
        {cur}
      </div>
      <div style={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: 8 }}>
        {KEYS.flat().map((k) => (
          <button key={k} onClick={() => press(k)} style={{ padding: 16, fontSize: 16 }}>
            {k}
          </button>
        ))}
      </div>
    </main>
  );
}
