/* 链接加速生成器 — 纯逻辑，无 Vue 依赖，可用 node 直接单测。
 * 输入任意 GitHub 链接，识别类型并规范化，产出走嵌入式 URL 的加速命令。
 * 嵌入式形态：http://<host>:<port>/https://github.com/... （无需信任 CA）。
 */
export function parseGitHubURL(raw) {
  let s = String(raw || '').trim()
  if (!s) return null
  if (/^(www\.)?(github\.com|raw\.githubusercontent\.com|gist\.github\.com|codeload\.github\.com)/i.test(s)) s = 'https://' + s
  let u
  try { u = new URL(s) } catch { return null }
  const host = u.hostname.toLowerCase()
  const parts = u.pathname.split('/').filter(Boolean).map(decodeURIComponent)
  const gh = 'github.com', rawH = 'raw.githubusercontent.com', gistH = 'gist.github.com', coH = 'codeload.github.com'

  if (host === gistH) {
    if (parts.length < 2) return null
    return { kind: 'gist', user: parts[0], id: parts[1], canonical: 'https://gist.github.com/' + parts[0] + '/' + parts[1] }
  }
  if (host === rawH) {
    if (parts.length < 4) return null
    return { kind: 'raw', user: parts[0], repo: parts[1], ref: parts[2], path: parts.slice(3).join('/'),
      canonical: 'https://raw.githubusercontent.com/' + parts.join('/') }
  }
  if (host === coH) {
    if (parts.length < 4) return null
    const ref = parts.slice(3).join('/')
    return { kind: 'archive', user: parts[0], repo: parts[1], ref,
      canonical: 'https://codeload.github.com/' + parts[0] + '/' + parts[1] + '/' + parts[2] + '/' + ref }
  }
  if (host !== gh) return null
  if (parts.length === 0) return null
  const user = parts[0]
  if (parts.length === 1) return { kind: 'user', user, canonical: 'https://github.com/' + user }
  const repo = parts[1]
  const base = 'https://github.com/' + user + '/' + repo
  if (parts[2] === 'releases') {
    if (parts[3] === 'download' && parts.length >= 5) {
      const tag = parts[4], file = parts.slice(5).join('/')
      return { kind: 'release-asset', user, repo, tag, file, canonical: base + '/releases/download/' + tag + '/' + file }
    }
    if (parts[3] === 'tag' && parts.length >= 5) {
      return { kind: 'release', user, repo, tag: parts[4], canonical: base + '/releases/tag/' + parts[4] }
    }
    return { kind: 'releases', user, repo, canonical: base + '/releases' }
  }
  if (parts[2] === 'blob' && parts.length >= 5) {
    const ref = parts[3], path = parts.slice(4).join('/')
    return { kind: 'blob', user, repo, ref, path, canonical: 'https://raw.githubusercontent.com/' + user + '/' + repo + '/' + ref + '/' + path,
      original: base + '/blob/' + parts.slice(3).join('/') }
  }
  if (parts[2] === 'raw' && parts.length >= 5) {
    const ref = parts[3], path = parts.slice(4).join('/')
    return { kind: 'raw', user, repo, ref, path, canonical: 'https://raw.githubusercontent.com/' + user + '/' + repo + '/' + ref + '/' + path }
  }
  if (parts[2] === 'tree' && parts.length >= 4) {
    return { kind: 'tree', user, repo, ref: parts[3], sub: parts.slice(4).join('/'), canonical: base + '/tree/' + parts.slice(3).join('/') }
  }
  if (parts[2] === 'archive' && parts.length >= 4) {
    return { kind: 'archive', user, repo, ref: parts[3], canonical: base + '/archive/' + parts[3] }
  }
  return { kind: 'repo', user, repo, canonical: base }
}

export function buildCmds(info, prefix) {
  if (!info) return []
  const P = String(prefix || '').replace(/\/$/, '')
  const embed = (url) => P + '/' + url.replace(/^https?:\/\//, 'https://')
  const out = []
  const isDownload = ['raw', 'blob', 'release-asset', 'archive'].includes(info.kind)

  if (['repo', 'tree'].includes(info.kind)) {
    const url = 'https://github.com/' + info.user + '/' + info.repo
    out.push({ tag: 'GIT', title: '克隆仓库', code: 'git clone ' + embed(url) + '.git', desc: '走镜像加速，无需 CA' })
  }
  if (isDownload) {
    const url = info.canonical
    const refName = (info.ref || '').split('/').pop()
    const file = (info.file || (info.path && info.path.split('/').pop()) || (info.kind === 'archive' ? (info.repo + '-' + refName + '.zip') : 'download')).split('?')[0]
    out.push({ tag: 'CURL', title: 'curl 下载', code: 'curl -L -o "' + file + '" "' + embed(url) + '"', desc: '断点续传可加 -C -' })
    out.push({ tag: 'WGET', title: 'wget 下载', code: 'wget -c "' + embed(url) + '"', desc: '-c 支持断点续传' })
  }
  out.push({ tag: 'WEB', title: '浏览器打开', code: embed(info.canonical), desc: info.kind === 'blob' ? 'blob 已转 raw，直达文件' : '粘贴到地址栏即可' })
  return out
}

export function kindLabel(kind) {
  return {
    repo: '仓库', user: '用户主页', tree: '目录', blob: '文件（blob→raw）', raw: 'Raw 文件',
    gist: 'Gist', releases: 'Release 列表', release: 'Release 标签', 'release-asset': 'Release 附件', archive: '源码归档',
  }[kind] || kind || '链接'
}
