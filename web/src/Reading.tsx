import { memo, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import Markdown, { type Components } from 'react-markdown'
import { Check, ChevronDown, Copy, List } from 'lucide-react'
import hljs from 'highlight.js/lib/common'
import 'highlight.js/styles/github-dark.css'
import './reading.css'

function CodeBlock({ source, language }: { source: string; language: string }) {
  const [status, setStatus] = useState('复制')
  const code = useRef<HTMLElement>(null)
  const html = useMemo(() => {
    if (!language || !hljs.getLanguage(language)) return null
    return hljs.highlight(source, { language, ignoreIllegals: true }).value
  }, [source, language])

  useEffect(() => {
    if (status === '复制') return
    const timer = window.setTimeout(() => setStatus('复制'), 2200)
    return () => window.clearTimeout(timer)
  }, [status])

  async function copy() {
    try {
      await navigator.clipboard.writeText(source)
      setStatus('已复制')
    } catch {
      const selection = window.getSelection()
      if (code.current && selection) selection.selectAllChildren(code.current)
      setStatus('请手动复制')
    }
  }

  return <div className="reading-code">
    <div className="reading-toolbar">
      <span>{language || '纯文本'}</span>
      <button type="button" onClick={copy} aria-live="polite">
        {status === '已复制' ? <Check size={15} /> : <Copy size={15} />}
        {status}
      </button>
    </div>
    <pre tabIndex={0}>{html === null
      ? <code ref={code}>{source}</code>
      : <code ref={code} className="hljs" dangerouslySetInnerHTML={{ __html: html }} />}
    </pre>
  </div>
}

const components: Components = {
  pre({ node, children }) {
    const code = node?.children[0]
    if (code?.type !== 'element' || code.tagName !== 'code') return <pre>{children}</pre>
    const value = code.children[0]
    const language = String(code.properties.className || '').match(/language-([^\s,]+)/)?.[1] || ''
    return <CodeBlock language={language} source={value?.type === 'text' ? value.value.replace(/\n$/, '') : ''} />
  },
}

const Body = memo(function Body({ content }: { content: string }) {
  return <Markdown components={components}>{content}</Markdown>
})

type Section = { id: string; title: string; level: number }

export default function Reading({ content }: { content: string }) {
  const body = useRef<HTMLDivElement>(null)
  const progress = useRef<HTMLProgressElement>(null)
  const [sections, setSections] = useState<Section[]>([])
  const [current, setCurrent] = useState('')

  useLayoutEffect(() => {
    const root = body.current!
    const headings = Array.from(root.querySelectorAll<HTMLElement>('h1,h2,h3,h4,h5,h6'))
    setSections(headings.map((heading, index) => {
      heading.id = 'section-' + (index + 1)
      heading.tabIndex = -1
      const title = heading.textContent?.trim() || heading.querySelector('img')?.alt || '第 ' + (index + 1) + ' 节'
      return { id: heading.id, title, level: Number(heading.tagName[1]) }
    }))

    let frame = 0
    function update() {
      frame = 0
      const rect = root.getBoundingClientRect()
      const remaining = rect.bottom - window.innerHeight
      const distance = window.scrollY + remaining
      if (progress.current) progress.current.value = distance <= 0 ? 1 : Math.min(1, Math.max(0, window.scrollY / distance))
      let active = ''
      for (const heading of headings) {
        if (heading.getBoundingClientRect().top > 120) break
        active = heading.id
      }
      const focused = document.activeElement
      if (remaining <= 0 && focused instanceof HTMLElement && headings.includes(focused)) {
        active = focused.id
      }
      setCurrent(active)
    }
    function schedule() {
      if (!frame) frame = requestAnimationFrame(update)
    }
    const observer = new ResizeObserver(schedule)
    observer.observe(root)
    observer.observe(root.parentElement!)
    window.addEventListener('scroll', schedule, { passive: true })
    window.addEventListener('resize', schedule)
    schedule()
    return () => {
      observer.disconnect()
      window.removeEventListener('scroll', schedule)
      window.removeEventListener('resize', schedule)
      cancelAnimationFrame(frame)
    }
  }, [content])

  const base = sections.reduce((level, section) => Math.min(level, section.level), 6)
  return <div className="reading">
    <progress className="reading-progress" ref={progress} max={1} aria-label="阅读进度" />
    {sections.length > 0 && <aside className="reading-aside">
      <details className="reading-toc" open>
        <summary><List size={17} />文章目录<ChevronDown size={16} /></summary>
        <nav aria-label="文章目录">
          {sections.map(({ id, title, level }) => <a key={id} href={'#' + id}
            aria-current={current === id ? 'location' : undefined}
            style={{ paddingLeft: 14 + (level - base) * 12 }}
            onClick={event => {
              event.preventDefault()
              const target = document.getElementById(id)
              setCurrent(id)
              target?.focus({ preventScroll: true })
              target?.scrollIntoView({ block: 'start' })
            }}>{title}</a>)}
        </nav>
      </details>
    </aside>}
    <div ref={body} className="reading-body"><Body content={content} /></div>
  </div>
}
