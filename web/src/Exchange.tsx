import { useEffect, useState } from "react";
import { ArrowLeftRight } from "lucide-react";
import { api } from "./api";
import "./exchange.css";

type Quote = {
  rate: number;
  updatedAt: string;
  source: string;
  reference: boolean;
};
const currencies = {
  CNY: "人民币",
  USD: "美元",
  HKD: "港币",
  EUR: "欧元",
  JPY: "日元",
  GBP: "英镑",
  AUD: "澳元",
  CAD: "加元",
};
const options = Object.entries(currencies).map(([code, name]) => (
  <option key={code} value={code}>
    {code} · {name}
  </option>
));

export default function Exchange() {
  const [show, toggle] = useState(false);
  return (
    <>
      <button
        className="origin-link"
        aria-expanded={show}
        onClick={() => toggle(!show)}
      >
        FirstGinProj
      </button>
      。{show && <Calculator />}
    </>
  );
}
function Calculator() {
  const [amount, setAmount] = useState("100");
  const [from, setFrom] = useState("USD");
  const [to, setTo] = useState("CNY");
  const [quote, setQuote] = useState<Quote>();
  const [message, setMessage] = useState("");
  const [retry, setRetry] = useState(0);
  useEffect(() => {
    let current = true;
    setQuote(undefined);
    setMessage("");
    if (from !== to)
      api<Quote>("/quote?from=" + from + "&to=" + to)
        .then((q) => {
          if (current) setQuote(q);
        })
        .catch(() => {
          if (current) setMessage("暂时无法获取汇率");
        });
    return () => {
      current = false;
    };
  }, [from, to, retry]);
  const result = Number(amount) * (from === to ? 1 : (quote?.rate ?? 0));
  return (
    <section className="exchange" aria-label="汇率换算">
      <h2>那年的汇率换算器</h2>
      <div>第一个 Gin 项目的小彩蛋</div>
      <div className="pair">
        <select
          aria-label="原币种"
          value={from}
          onChange={(e) => setFrom(e.target.value)}
        >
          {options}
        </select>
        <button
          aria-label="互换币种"
          onClick={() => {
            setFrom(to);
            setTo(from);
          }}
        >
          <ArrowLeftRight size={20} />
        </button>
        <select
          aria-label="目标币种"
          value={to}
          onChange={(e) => setTo(e.target.value)}
        >
          {options}
        </select>
      </div>
      <input
        aria-label="换算金额"
        type="number"
        min="0"
        step="any"
        value={amount}
        onChange={(e) => setAmount(e.target.value)}
      />
      <output aria-live="polite">
        {!amount || Number(amount) < 0 || !Number.isFinite(result)
          ? "请输入有效金额"
          : from === to || quote
            ? "≈ " +
              result.toLocaleString("zh-CN", {
                minimumFractionDigits: 2,
                maximumFractionDigits: 4,
              }) +
              " " +
              to
            : message || "查询中…"}
      </output>
      {message && (
        <button onClick={() => setRetry((n) => n + 1)}>重新查询</button>
      )}
      {quote && (
        <small>
          1 {from} = {Number(quote.rate.toPrecision(7))} {to}
          <br />
          {quote.source} · {quote.updatedAt}
          {quote.reference ? " · 月度更新" : ""} · 仅供参考
        </small>
      )}
    </section>
  );
}
