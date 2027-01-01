import { useRef, useState } from 'react'
import Markdown from 'react-markdown'
import {
  Bold, Check, Code, Eye, Heading2, ImagePlus, Italic, Link2, List, Pencil,
  Quote, RotateCcw, Send, X,
} from 'lucide-react'
import { api, getUser, type Article } from './api'
import './studio.css'

type Props = {
  article?: Article
  onSaved: (a: Article) => void
  onCancel: () => void
}
type Fields = Pick<Article, 'title' | 'preview' | 'content' | 'category'> & { tagText: string }
const maxTags = 8
const maxTagLength = 24

function parseTags(text: string) {
  return [...new Set(text.split(/[,，]/).map(tag => tag.trim()).filter(Boolean))]
}

function tagError(tags: string[]) {
  if (tags.length > maxTags) return '最多添加 ' + maxTags + ' 个标签。'
  if (tags.some(tag => Array.from(tag).length > maxTagLength)) {
    return '每个标签最多 ' + maxTagLength + ' 个字符。'
  }
  return ''
}

function articleFields({ tagText, ...fields }: Fields) {
  return { ...fields, tags: parseTags(tagText) }
}

const categories = ['技术', '设计', '随笔']
const formats = [
  { name: '二级标题', icon: Heading2, start: '## ', end: '', sample: '标题' },
  { name: '加粗', icon: Bold, start: '**', end: '**', sample: '粗体文字' },
  { name: '斜体', icon: Italic, start: '*', end: '*', sample: '斜体文字' },
  { name: '引用', icon: Quote, start: '> ', end: '', sample: '引用文字' },
  { name: '无序列表', icon: List, start: '- ', end: '', sample: '列表项' },
  { name: '代码', icon: Code, start: '`', end: '`', sample: '代码' },
  { name: '链接', icon: Link2, start: '[', end: '](https://)', sample: '链接文字' },
]

function loadDraft(key: string | null, initial: Fields): { fields: Fields; status: string } {
  if (!key) return { fields: initial, status: '未登录，无法保存草稿' }
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return { fields: initial, status: '' }
    const data = JSON.parse(raw)
    if (['title', 'preview', 'content', 'category'].every(k => typeof data?.[k] === 'string')
      && categories.includes(data.category)
      && (data.tags === undefined || (Array.isArray(data.tags)
        && data.tags.every((tag: unknown) => typeof tag === 'string')))) {
      const { title, preview, content, category } = data
      const tagText = data.tags?.join('，') ?? initial.tagText
      return { fields: { title, preview, content, category, tagText }, status: '已恢复本地草稿' }
    }
    return { fields: initial, status: '本地草稿格式有误' }
  } catch {
    return { fields: initial, status: '无法读取本地草稿' }
  }
}

export default function Studio(props: Props) {
  const username = getUser()?.username
  const draftKey = username
    ? 'clickblog:studio:' + encodeURIComponent(username) + ':' + (props.article?.id ?? 'new')
    : null
  return <Editor key={draftKey} {...props} username={username} draftKey={draftKey} />
}

function Editor({ article, onSaved, onCancel, username, draftKey }: Props & {
  username: string | undefined
  draftKey: string | null
}) {
  const initial: Fields = {
    title: article?.title ?? '',
    preview: article?.preview ?? '',
    content: article?.content ?? '',
    category: article?.category ?? '技术',
    tagText: article?.tags?.join('，') ?? '',
  }
  const [{ fields, status }, setDraft] = useState(() => loadDraft(draftKey, initial))
  const [reading, setReading] = useState(false)
  const [pending, setPending] = useState<Article['status'] | null>(null)
  const imageInput = useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = useState(false)
  const busy = pending !== null || uploading
  const published = article?.status === 'published'
  const [error, setError] = useState('')
  const body = useRef<HTMLTextAreaElement>(null)
  const heading = useRef<HTMLInputElement>(null)
  const tagInput = useRef<HTMLInputElement>(null)
  const tags = parseTags(fields.tagText)
  const tagIssue = tagError(tags)
  const initialRaw = JSON.stringify(articleFields(initial))
  const dirty = JSON.stringify(articleFields(fields)) !== initialRaw
  const count = Array.from(fields.content.replace(/\s/g, '')).length

  function change(patch: Partial<Fields>) {
    const next = { ...fields, ...patch }
    const raw = JSON.stringify(articleFields(next))
    let message = '未登录，无法保存草稿'
    if (draftKey) {
      try {
        if (raw === initialRaw) {
          localStorage.removeItem(draftKey)
          message = ''
        } else {
          localStorage.setItem(draftKey, raw)
          message = '草稿已保存在本机'
        }
      } catch {
        message = '草稿保存失败，请先复制内容'
      }
    }
    setError('')
    setDraft({ fields: next, status: message })
  }

  function format({ start, end, sample }: typeof formats[number]) {
    const area = body.current
    if (!area) return
    const { selectionStart: from, selectionEnd: to, value } = area
    const text = value.slice(from, to) || sample
    const newline = !end && from && value[from - 1] !== '\n' ? '\n' : ''
    const prefix = newline + start
    const inside = end ? text : text.split('\n').join('\n' + start)
    change({ content: value.slice(0, from) + prefix + inside + end + value.slice(to) })
    requestAnimationFrame(() => {
      area.focus()
      area.setSelectionRange(from + prefix.length, from + prefix.length + inside.length)
    })
  }

  async function upload(file: File) {
    const area = body.current
    if (busy || !area) return
    if (!username || getUser()?.username !== username) {
      setError('登录状态已改变，请重新登录后再上传。')
      return
    }
    if (!['image/png', 'image/gif', 'image/jpeg'].includes(file.type) || file.size > 5 * 1024 * 1024) {
      setError('请选择不超过 5 MiB 的 PNG、GIF 或 JPEG 图片。')
      return
    }
    const { selectionStart: from, selectionEnd: to, value } = area
    const formData = new FormData()
    formData.append('image', file)
    setError('')
    setUploading(true)
    try {
      const { url } = await api<{ url: string }>('/uploads', { method: 'POST', body: formData })
      const alt = (value.slice(from, to) || '图片描述').replace(/([\\[\]])/g, '\\$1')
      const image = '![' + alt + '](' + url + ')'
      change({ content: value.slice(0, from) + image + value.slice(to) })
      requestAnimationFrame(() => {
        area.focus()
        area.setSelectionRange(from + 2, from + 2 + alt.length)
      })
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : '图片上传失败，请稍后重试。')
    } finally {
      setUploading(false)
    }
  }

  async function submit(target: Article['status']) {
    if (busy) return
    if (!username || getUser()?.username !== username) {
      setError('登录状态已改变，请重新登录后再提交。')
      return
    }
    const title = fields.title.trim()
    if (!title || !fields.content.trim()) {
      setError(!title ? '请填写文章标题。' : '请填写文章正文。')
      setReading(false)
      requestAnimationFrame(() => (!title ? heading.current : body.current)?.focus())
      return
    }
    if (tagIssue) {
      tagInput.current?.focus()
      return
    }
    if (published && target === 'draft' &&
      !window.confirm('确定撤回发布并保存当前修改？文章将转为草稿，访客将无法查看。')) return
    const preview = fields.preview.trim() || (target === 'published'
      ? Array.from(fields.content.trim().replace(/\s+/g, ' ')).slice(0, 100).join('')
      : '')
    setPending(target)
    setError('')
    let saved: Article
    try {
      saved = await api<Article>(article ? '/articles/' + article.id : '/articles', {
        method: article ? 'PUT' : 'POST',
        body: JSON.stringify({ ...articleFields(fields), title, preview, status: target }),
      })
    } catch (reason) {
      setPending(null)
      setError(reason instanceof Error ? reason.message : '提交失败，请稍后重试。')
      return
    }
    try {
      if (draftKey) localStorage.removeItem(draftKey)
    } catch {
      // Storage may be blocked even when the server has saved the article.
    }
    setPending(null)
    onSaved(saved)
  }

  return (
    <form className="studio" onSubmit={event => event.preventDefault()} aria-label={article ? '编辑文章' : '写文章'}>
      <header className="studio-head">
        <button type="button" disabled={busy} onClick={() => {
          if (!dirty || status === '已恢复本地草稿' || status === '草稿已保存在本机' || window.confirm('草稿未保存，确定离开吗？')) onCancel()
        }}><X />取消</button>
        <strong>{published ? '已发布' : article ? '草稿' : '写文章'}</strong>
        <button type="button" className="studio-draft" disabled={busy}
          onClick={() => submit('draft')}>
          {pending === 'draft' ? '保存中…' : published ? '撤回发布' : '保存草稿'}
        </button>
        <button type="button" className="studio-submit" disabled={busy}
          onClick={() => submit('published')}>
          {published ? <Check /> : <Send />}
          {pending === 'published' ? '提交中…' : published ? '保存修改' : '发布文章'}
        </button>
      </header>
      {error && <p className="studio-error" role="alert">{error}</p>}
      <fieldset disabled={busy} className="studio-sheet">
        <div className="studio-meta">
          <label htmlFor="studio-category">分类</label>
          <select id="studio-category" value={fields.category}
            onChange={e => change({ category: e.target.value as Fields['category'] })}>
            {categories.map(item => <option key={item}>{item}</option>)}
          </select>
          <span role="status">{status}</span>
          {dirty && <button type="button" onClick={() => {
            if (window.confirm(article ? '放弃本地修改并恢复原文？' : '清空这篇草稿？')) change(initial)
          }}><RotateCcw />{article ? '恢复原文' : '清空'}</button>}
        </div>
        <input ref={heading} id="studio-title" aria-label="文章标题" aria-required="true" value={fields.title}
          placeholder="输入文章标题" onChange={e => change({ title: e.target.value })} />
        <textarea className="studio-summary" rows={2} aria-label="文章摘要"
          placeholder="添加摘要，留空将在发布时截取正文前 100 字" value={fields.preview}
          onChange={e => change({ preview: e.target.value })} />
        <div className="studio-tags">
          <label htmlFor="studio-tags">标签</label>
          <input id="studio-tags" ref={tagInput} value={fields.tagText}
            placeholder="例如 React，前端"
            aria-invalid={!!tagIssue} aria-describedby="studio-tag-help studio-tag-error"
            onChange={e => change({ tagText: e.target.value })}
            onBlur={() => {
              const tagText = tags.join('，')
              if (tagText !== fields.tagText) change({ tagText })
            }} />
          <span id="studio-tag-help">逗号分隔，每个最多 {maxTagLength} 字 · {tags.length}/{maxTags}</span>
          <span id="studio-tag-error" role="alert">{tagIssue}</span>
        </div>
        <div className="studio-tools">
          {!reading && <div role="group" aria-label="Markdown 格式">
            {formats.map(item => <button type="button" key={item.name} title={item.name}
              aria-label={item.name} onMouseDown={e => e.preventDefault()}
              onClick={() => format(item)}><item.icon /></button>)}
            <input ref={imageInput} hidden type="file" accept="image/png,image/gif,image/jpeg"
              onChange={event => {
                const file = event.currentTarget.files?.[0]
                event.currentTarget.value = ''
                if (file) void upload(file)
              }} />
            <button type="button" title="插入图片（PNG、GIF、JPEG，最大 5 MiB）"
              aria-label="插入图片" onMouseDown={event => event.preventDefault()}
              onClick={() => imageInput.current?.click()}><ImagePlus /></button>
          </div>}
          {uploading && <span className="studio-upload" role="status">图片上传中…</span>}
          <button type="button" className="studio-switch" onClick={() => setReading(!reading)}>
            {reading ? <><Pencil />继续编辑</> : <><Eye />预览</>}
          </button>
        </div>
        <textarea ref={body} hidden={reading} className="studio-body" aria-label="文章正文"
          aria-required="true" placeholder="开始写作，支持 Markdown…" value={fields.content}
          onChange={e => change({ content: e.target.value })} />
        {reading && <article className="studio-render" aria-label="正文预览">
          {fields.content.trim() ? <Markdown>{fields.content}</Markdown> : '暂无正文可预览'}
        </article>}
        <footer><span>Markdown</span><span>{count} 字</span></footer>
      </fieldset>
    </form>
  )
}

