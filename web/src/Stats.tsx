import { useEffect, useState } from "react";
import { api } from "./api";
import "./stats.css";

type Report = {
  total: number;
  today: number;
  daily: { date: string; views: number }[];
  top: { id: number; title: string; views: number }[];
};
const format = (n: number) => n.toLocaleString("zh-CN");

export default function Stats() {
  const [report, setReport] = useState<Report>();
  const [error, setError] = useState("");
  const [revision, refresh] = useState(0);
  useEffect(() => {
    let active = true;
    api<Report>("/manage/stats")
      .then((r) => {
        if (active) setReport(r);
      })
      .catch((e) => {
        if (active) setError(e.message);
      });
    return () => {
      active = false;
    };
  }, [revision]);
  if (error)
    return (
      <p role="alert">
        {error}{" "}
        <button
          onClick={() => {
            setError("");
            refresh((n) => n + 1);
          }}
        >
          重试
        </button>
      </p>
    );
  if (!report) return <p role="status">正在加载访问统计…</p>;
  const max = Math.max(1, ...report.daily.map((d) => d.views));
  const week = report.daily.reduce((sum, d) => sum + d.views, 0);
  return (
    <div className="traffic">
      <h1>访问统计</h1>
      <dl>
        {[
          ["今日", report.today],
          ["近七天", week],
          ["累计", report.total],
        ].map(([label, n]) => (
          <div key={label}>
            <dt>{label}浏览</dt>
            <dd>{format(Number(n))}</dd>
          </div>
        ))}
      </dl>
      <h2>近七天浏览量</h2>
      <ol className="trend">
        {report.daily.map(({ date, views }) => (
          <li key={date}>
            <strong>{format(views)}</strong>
            <i style={{ height: (views / max) * 130 + "px" }} />
            <time dateTime={date}>{date.slice(5).replace("-", "/")}</time>
          </li>
        ))}
      </ol>
      <p className="meta">
        按 UTC 日期统计。每次打开文章计一次，刷新会重复计数。
      </p>
      <h2>热门文章</h2>
      {report.top.length === 0 && <p>还没有文章被阅读。</p>}
      {report.top.map((a, i) => (
        <a className="entry" key={a.id} href={"/posts/" + a.id}>
          <span className="meta">{String(i + 1).padStart(2, "0")}</span>
          <strong>{a.title}</strong>
          <span>{format(a.views)}</span>
        </a>
      ))}
    </div>
  );
}
