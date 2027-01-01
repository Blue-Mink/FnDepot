import { parseGitHubURL, buildCmds, kindLabel } from './linkgen.js'

let pass = 0, fail = 0
function eq(actual, expected, name) {
  const a = JSON.stringify(actual), e = JSON.stringify(expected)
  if (a === e) { pass++ } else { fail++; console.log('FAIL', name, '\n  got:', a, '\n  exp:', e) }
}
function ok(cond, name) { if (cond) pass++; else { fail++; console.log('FAIL', name) } }

const P = 'http://192.0.2.10:37710'

eq(parseGitHubURL('https://github.com/Blue-Mink/dog-dev').kind, 'repo', '仓库主页')
eq(parseGitHubURL('github.com/Blue-Mink/dog-dev').kind, 'repo', '省略协议补全')
eq(parseGitHubURL('https://github.com/Blue-Mink').kind, 'user', '用户主页')
eq(parseGitHubURL('https://github.com/Blue-Mink/dog-dev/tree/main/internal').kind, 'tree', '目录')
eq(parseGitHubURL('https://github.com/Blue-Mink/dog-dev/blob/main/README.md').kind, 'blob', 'blob 文件')
eq(parseGitHubURL('https://github.com/Blue-Mink/dog-dev/releases').kind, 'releases', 'release 列表')
eq(parseGitHubURL('https://github.com/Blue-Mink/dog-dev/releases/tag/v1.2.6').kind, 'release', 'release 标签')
eq(parseGitHubURL('https://github.com/Blue-Mink/dog-dev/releases/download/v1.2.6/a.fpk').kind, 'release-asset', 'release 附件')
eq(parseGitHubURL('https://raw.githubusercontent.com/Blue-Mink/dog-dev/main/README.md').kind, 'raw', 'raw 链接')
eq(parseGitHubURL('https://gist.github.com/user/abc123').kind, 'gist', 'gist')
eq(parseGitHubURL('https://codeload.github.com/Blue-Mink/dog-dev/tar.gz/refs/heads/main').kind, 'archive', 'codeload 归档')
eq(parseGitHubURL('https://example.com/foo'), null, '非 GitHub 拒绝')
eq(parseGitHubURL(''), null, '空串拒绝')
eq(parseGitHubURL('not a url'), null, '垃圾输入拒绝')

const blob = parseGitHubURL('https://github.com/Blue-Mink/dog-dev/blob/main/README.md')
eq(blob.canonical, 'https://raw.githubusercontent.com/Blue-Mink/dog-dev/main/README.md', 'blob 转 raw')
ok(blob.original.includes('/blob/'), '保留原始 blob 链接')

const repoCmds = buildCmds(parseGitHubURL('https://github.com/Blue-Mink/dog-dev'), P)
eq(repoCmds.map(c => c.tag), ['GIT', 'WEB'], '仓库生成 GIT+WEB')
ok(repoCmds[0].code.startsWith('git clone ' + P + '/https://github.com/'), 'clone 走嵌入式 URL')

const blobCmds = buildCmds(blob, P)
eq(blobCmds.map(c => c.tag), ['CURL', 'WGET', 'WEB'], 'blob 生成 CURL+WGET+WEB')
ok(blobCmds[0].code.includes('raw.githubusercontent.com'), 'curl 用 raw 不是 blob')
ok(blobCmds[0].code.includes('README.md'), 'curl 文件名正确')
ok(blobCmds[2].code.includes('raw.githubusercontent.com'), 'WEB 打开也是 raw')

const asset = parseGitHubURL('https://github.com/Blue-Mink/dog-dev/releases/download/v1.2.6/a.fpk')
const assetCmds = buildCmds(asset, P)
ok(assetCmds[0].code.includes('a.fpk'), 'release 附件文件名')
ok(assetCmds[0].code.includes('releases/download/v1.2.6/a.fpk'), 'release 附件 URL')

const arch = parseGitHubURL('https://codeload.github.com/Blue-Mink/dog-dev/tar.gz/refs/heads/main')
ok(buildCmds(arch, P)[0].code.includes('dog-dev-main.zip'), '归档默认文件名')

eq(kindLabel('blob'), '文件（blob→raw）', '标签 blob')
eq(kindLabel('repo'), '仓库', '标签 repo')

console.log('\n' + (fail === 0 ? 'ALL PASS' : fail + ' FAILED') + ' — ' + pass + ' passed / ' + (pass + fail) + ' total')
process.exit(fail === 0 ? 0 : 1)
