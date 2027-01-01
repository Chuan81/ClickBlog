import { useEffect, useState } from 'react'
import { ArrowUpRight, Heart, PenLine, Search, X } from 'lucide-react'
import { api, type Article } from './api'
import './reader.css'

type ReaderProps = {
  articles: Article[]
  onOpen: (id: number) => void
  onWrite?: () => void
}

const categories = ['全部', '技术', '设计', '随笔']
const blue = '#2563eb'
const ink = '#111111'
const paper = '#f6f3e9'

function Stripes({ x, y, color = ink }: { x: number; y: number; color?: string }) {
  return (
    <g transform={`translate(${x} ${y})`} fill={color}>
      {Array.from({ length: 8 }, (_, i) => (
        <rect key={i} x={i * 15} width="7.5" height="120" />
      ))}
    </g>
  )
}

function Dots({ x, y }: { x: number; y: number }) {
  return (
    <g transform={`translate(${x} ${y})`}>
      {Array.from({ length: 36 }, (_, i) => (
        <circle key={i} cx={10 + (i % 6) * 20} cy={10 + Math.floor(i / 6) * 20} r="4" />
      ))}
    </g>
  )
}

function Star({ x, y, color }: { x: number; y: number; color: string }) {
  return (
    <g transform={`translate(${x} ${y})`} fill={color}>
      {Array.from({ length: 8 }, (_, i) => (
        <rect key={i} x="-12" y="-106" width="24" height="212" transform={`rotate(${i * 22.5})`} />
      ))}
    </g>
  )
}

const covers = [
  <g>
    <path fill={blue} d="M0 0h360v240H0z" />
    <circle cx="120" cy="120" r="120" />
    <Star x={120} y={120} color={paper} />
    <path fill={paper} d="M240 0h120v120H240z" />
    <Dots x={240} y={0} />
    <path d="M360 0h120v240H360z" />
    <path fill={blue} d="M360 0a120 120 0 0 1 0 240z" />
    <circle cx="360" cy="180" r="60" fill={paper} />
    <Stripes x={0} y={240} />
    <path fill={blue} d="M120 360a120 120 0 0 1 120-120v120z" />
    <path d="M240 240h240v120H360a120 120 0 0 1-120-120" />
    <Stripes x={360} y={240} color={paper} />
  </g>,
  <g>
    <circle cx="354" cy="98" r="76" fill={blue} />
    {[0, 1, 2, 3, 4, 5].map(i => (
      <path key={i} d={`M${i * 32 - 32} 360V175a145 145 0 0 1 290 0v185`}
        fill="none" stroke={ink} strokeWidth="14" />
    ))}
    <path fill={blue} d="M0 360V180h240v180z" />
    <path d="M240 360V180h240z" />
    <circle cx="120" cy="240" r="60" fill={paper} />
  </g>,
  <g>
    <path fill={blue} d="M0 0h480v360H0z" />
    <path d="M0 0h240v360H0z" />
    {[60, 180, 300].map(y => <ellipse key={y} cx="120" cy={y} rx="120" ry="60" fill={paper} />)}
    <Star x={360} y={150} color={ink} />
    <circle cx="360" cy="150" r="32" fill={paper} />
  </g>,
  <g>
    <circle cx="240" cy="180" r="164" fill={blue} />
    <path d="M0 0h240v180H0z" />
    <Stripes x={0} y={60} color={paper} />
    <Stripes x={120} y={60} color={paper} />
    <circle cx="240" cy="180" r="78" fill={paper} />
    <Dots x={360} y={180} />
  </g>,
  <g>
    {[0, 120, 240, 360].map(x => (
      <g key={x} transform={`translate(${x} 0)`}>
        <path fill={blue} d="M0 0h120v180L0 300z" />
        <path d="M0 300l120-120v180H0z" />
        <circle cx="60" cy="104" r="54" fill={x % 240 ? paper : ink} />
      </g>
    ))}
  </g>,
]

function Cover({ variant }: { variant: number }) {
  return (
    <svg className="cb-cover" viewBox="0 0 480 360" preserveAspectRatio="xMidYMid slice"
      fill={ink} aria-hidden="true">
      <rect width="480" height="360" fill={paper} />
      {covers[variant]}
    </svg>
  )
}

function Story({ article, variant, onOpen, tag, onTag, compact = false }: {
  tag: string
  onTag: (tag: string) => void
  article: Article
  variant: number
  compact?: boolean
  onOpen: ReaderProps['onOpen']
}) {
  const featured = variant === 0 && !compact
  const tags: string[] = 'tags' in article && Array.isArray(article.tags) ? article.tags : []
  const Heading = featured ? 'h1' : 'h3'
  return (
    <article className={featured ? 'cb-feature' : 'cb-story'}>
      <Cover variant={variant} />
      <div className="cb-copy">
        <div className="cb-kicker">
          {featured && <span>最新发布</span>}
          {article.category}
        </div>
        <Heading>
          <button type="button" onClick={() => onOpen(article.id)}>{article.title}</button>
        </Heading>
        {article.preview && <p>{article.preview}</p>}
        {tags.length > 0 && (
          <div className="cb-tags">
            {tags.map(item => (
              <button key={item} type="button" aria-pressed={tag === item}
                onClick={() => onTag(tag === item ? '' : item)}>
                <span aria-hidden="true">#</span>{item}
              </button>
            ))}
          </div>
        )}
        <div className="cb-meta">
          <span>{article.author}</span>
          <time dateTime={article.createdAt}>{article.createdAt.slice(0, 10)}</time>
          <span className={article.liked ? 'cb-liked' : undefined}>
            <Heart size={15} fill={article.liked ? 'currentColor' : 'none'} aria-hidden="true" />
            {article.likes}<span className="cb-sr"> 个赞</span>
          </span>
        </div>
        {featured && <span className="cb-read">阅读全文 <ArrowUpRight size={19} /></span>}
      </div>
    </article>
  )
}

const emptyFilters = { q: '', tag: '', category: '' }
type Filters = typeof emptyFilters

function readFilters(): Filters {
  const params = new URLSearchParams(location.search)
  const category = params.get('category')
  return {
    q: params.get('q') ?? '',
    tag: params.get('tag') ?? '',
    category: category === '全部' ? '' : category ?? '',
  }
}

function searchParams(filters: Filters, params = new URLSearchParams()) {
  for (const [key, value] of Object.entries(filters)) {
    if (value.trim()) params.set(key, value.trim())
    else params.delete(key)
  }
  return params
}

function useArticleSearch(search: string) {
  const [response, setResponse] = useState<{ search: string; items: Article[] | null }>()
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    setResponse(undefined)
    if (!search) return

    const controller = new AbortController()
    const { signal } = controller
    const timer = window.setTimeout(async () => {
      try {
        const items = await api<Article[]>('/articles?' + search, { signal })
        if (!signal.aborted) setResponse({ search, items })
      } catch {
        if (!signal.aborted) setResponse({ search, items: null })
      }
    }, 250)

    return () => {
      window.clearTimeout(timer)
      controller.abort()
    }
  }, [search, attempt])

  return {
    items: response?.search === search ? response.items : undefined,
    retry: () => setAttempt(value => value + 1),
  }
}

export default function Reader({ articles, onOpen, onWrite }: ReaderProps) {
  const [filters, setFilters] = useState(readFilters)
  const { q, tag, category } = filters
  const search = searchParams(filters).toString()
  const { items, retry } = useArticleSearch(search)
  const featured = search ? undefined : articles[0]
  const results = search ? items : articles.slice(1)

  useEffect(() => {
    const restore = () => setFilters(readFilters())
    window.addEventListener('popstate', restore)
    return () => window.removeEventListener('popstate', restore)
  }, [])

  function updateFilters(patch: Partial<Filters>, replace = false) {
    const next = { ...filters, ...patch }
    const url = new URL(location.href)
    searchParams(next, url.searchParams)
    if (url.href !== location.href) {
      if (replace) history.replaceState(history.state, '', url)
      else history.pushState(history.state, '', url)
    }
    setFilters(next)
  }

  const storyProps = { onOpen, tag, onTag: (tag: string) => updateFilters({ tag }) }
  const tabs = category && !categories.includes(category) ? [...categories, category] : categories

  return (
    <div className="cb-reader">
      {featured && <Story article={featured} variant={0} {...storyProps} />}
      <section aria-label="文章列表">
        <div className="cb-tools">
          <h2>{search ? '搜索结果' : '最新文章'}</h2>
          <div className="cb-tabs" role="group" aria-label="文章分类">
            {tabs.map(item => (
              <button key={item} type="button" aria-pressed={(category || '全部') === item}
                onClick={() => updateFilters({ category: item === '全部' ? '' : item })}>{item}</button>
            ))}
          </div>
          <div className="cb-search">
            <Search size={18} aria-hidden="true" />
            <input aria-label="搜索文章" placeholder="搜索文章…" value={q}
              onChange={event => updateFilters({ q: event.target.value }, true)} />
            {q && <button type="button" aria-label="清空搜索" onClick={() => updateFilters({ q: '' }, true)}>
              <X size={16} />
            </button>}
          </div>
        </div>
        {tag && (
          <div className="cb-tags">
            <button type="button" aria-label={`移除标签 ${tag}`} onClick={() => updateFilters({ tag: '' })}>
              #{tag} <X size={14} aria-hidden="true" />
            </button>
          </div>
        )}
        {results === undefined ? (
          <p className="cb-empty" role="status">正在搜索…</p>
        ) : results === null ? (
          <div className="cb-empty">
            <p role="alert">搜索失败，请稍后重试</p>
            <button type="button" onClick={retry}>重新搜索</button>
          </div>
        ) : <>
          <span className="cb-sr" role="status">共 {results.length + (featured ? 1 : 0)} 篇文章</span>
          {results.map((article, index) => (
            <Story compact key={article.id} article={article} variant={index % (covers.length - 1) + 1}
              {...storyProps} />
          ))}
          {!results.length && (
            <div className="cb-empty">
              {featured ? onWrite && <button type="button" onClick={onWrite}><PenLine size={16} />写一篇文章</button> : search ? <>
                <p>没有找到匹配的文章</p>
                <button type="button" onClick={() => updateFilters(emptyFilters)}>查看全部文章</button>
              </> : <>
                <p>还没有发布文章</p>
                {onWrite && <button type="button" onClick={onWrite}><PenLine size={16} />写第一篇文章</button>}
              </>}
            </div>
          )}
        </>}
      </section>
    </div>
  )
}
