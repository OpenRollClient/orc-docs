import fs from 'fs'
import path from 'path'
import {marked} from 'marked'
import {parse} from 'yaml'

const base='/orc-docs/', repo='https://github.com/OpenRollClient/orc-docs', version='v0.1.0'
const source=repo+'/blob/'+version+'/', releases=repo+'/releases/', assets=releases+'download/'+version+'/'
const read=p=>fs.readFileSync('../'+p,'utf8').replaceAll('\r','')
const escape=s=>s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
const out=path.resolve(process.env.PREVIEW==='1'?'../.tmp/preview/orc-docs':'../.tmp/pages')
if(process.env.PREVIEW!=='1'&&fs.existsSync(out))throw Error('Build into a fresh .tmp/pages directory')
if(!fs.existsSync(out))fs.mkdirSync(out,{recursive:true})
for(const f of ['brand','style.css','app.js'])fs.cpSync(f,out+'/'+f,{recursive:true})
fs.writeFileSync(out+'/.nojekyll','')
const markdown=(md,file)=>marked.parse(md).replace(/href="(?!https?:|#)([^"]+)"/g,(_,p)=>{
 const ref=path.posix.normalize(path.posix.join(path.posix.dirname(file),p))
 if(!fs.existsSync('../'+ref))throw Error('Missing reference '+ref)
 return 'href="'+(fs.statSync('../'+ref).isDirectory()?source.replace('/blob/','/tree/'):source)+ref+'"'
})
const entries=[],pages=[]
const page=(url,title,group,html,keywords='')=>{
 pages.push({url,title,group,html})
 if(url)entries.push({url:base+url,title,group,keywords})
}
const link=(url,label,cls='')=>`<a class="${cls}" href="${url}">${label}</a>`
const copy=(id,cmd)=>`<div class="shell"><code tabindex="0">${escape(cmd).replace(/--skill (.+)$/, '<span>--skill $1</span>')}</code><button class="copy" type="button" aria-label="Copy command for ${id}"><span>Copy</span></button></div>`
const cdn='https://cdn.openrollclient.com/v20260319/'
const skills={
 'orc-docs':['backgrounds','Write a feature brief, draft tasks and track approvals.'],
 'ogt-cli':['logic','Inspect a documentation workspace from the terminal.'],
 'orc-code-rules':['contract','Trace a review finding to its rule and source file.'],
 'orc-core-dev':['globe','Review service contracts and deterministic tests.'],
 'orc-front-dev':['portal_up','Diagnose reactive animation and page visibility.'],
 'orc-back-dev':['login','Plan a PocketBase migration, hooks and tests.'],
 'ast-grep':['scroll_search','Search code by structure with reusable rules.'],
 'ast-grep-outline':['runes_branch','Map imports, exports and symbols before reading a file.'],
 jq:['hand_spectral','Select and transform JSON from the command line.']
}
const agents={
 'docs-board-verifier':['map_search','Check board structure, ownership and completion evidence.'],
 'orc-test-auditor':['bugs','Find tests that pass when the behavior breaks.'],
 'rules-compliance-reviewer':['money_libra','Check a change against the project’s coding rules.']
}
const art=(id,size=72)=>`<img class="paint" src="${cdn}icons/${id}.png" alt="" width="${size}" height="${size}" decoding="async">`
const intro=(label,title,text)=>`<div class="intro"><div class="eyebrow">${label}</div><h1>${title}</h1><p>${text}</p></div>`
const orc='https://openrollclient.com/', steam='https://store.steampowered.com/app/3325630/'
const showcase=`<section class="showcase wrap" aria-labelledby="orc-title">
 ${art('dices',124)}
 <div><h2 id="orc-title">Built for OpenRollClient</h2>
 <p>We use these tools to plan features and review changes to our virtual tabletop. Try the same workflow in your own project with ${link(base+'examples/','a sample board')}.</p></div>
 <div class="destinations">${link(orc,'OpenRollClient.com','primary')}${link(steam,'View on Steam','store')}
 <small>The Steam link may open the storefront until the listing is public.</small></div>
</section>`
const groups={}
for(const kind of ['Skills','Agents']){
 const skill=kind==='Skills',dir=skill?'skills':'docs/agents'
 const ids=Object.keys(skill?skills:agents)
 const cards=[]
 for(const id of ids){
  const file=dir+'/'+id+'/'+(skill?'SKILL':'AGENT')+'.md'
  const [,header,body]=read(file).match(/^---\n([\s\S]*?)\n---\n([\s\S]*)/)
  const meta=parse(header), desc=meta.description.trim()
  if(meta.name!==id)throw Error(file)
  const route=kind.toLowerCase()+'/'+id+'/'
  const [icon,short]=(skill?skills:agents)[id]
  const install=skill?copy(id,'bunx --bun skills add OpenRollClient/orc-docs --skill '+id):''
  cards.push(`<article class="entry"><a href="${base+route}">${art(icon,88)}<div><h3>${id}</h3><p>${escape(short)}</p></div></a>${install}</article>`)
  page(route,id,kind,`<section class="detail">${art(icon,128)}${link(base+kind.toLowerCase()+'/','All '+kind.toLowerCase(),'back')}${intro(kind.slice(0,-1),id,escape(desc))}${install||'<p>Read-only role · '+meta.steps+' steps · '+meta.tools.join(', ')+'</p>'}<p>${link(source+file,'View '+path.basename(file)+' on GitHub')}</p><div class="prose">${markdown(body.replace(/^\s*# [^\n]+/,'').replace(/^# /gm,'## '),file)}</div></section>`,desc+' '+body)
 }
 groups[kind]=`<div class="ledger">${cards.join('')}</div>`
 page(kind.toLowerCase()+'/',kind,kind,intro('Catalog',kind,skill?'Copy a command into your project terminal. Choose a target in the installer and review the files it adds.':'Explore the review roles. Read each definition before generating local agent files.')+groups[kind]+(skill?'<h2>List every skill</h2>'+copy('discovery','bunx --bun skills add OpenRollClient/orc-docs --list'):'<p>'+link(base+'ogt/#build','How to preview generated agent files')+'</p>'))
}
const section=(kind,extra)=>`<div class="heading"><h2>${kind}</h2><i></i>${extra}</div>`+groups[kind]
page('','ORC Docs','Home',
 section('Skills',link(base+'skills/','Installation guide'))+
 section('Agents',link(base+'agents/','Review roles')))
const exe=process.platform==='win32'?'../.tmp/ogt.exe':'../.tmp/ogt'
const help=(...args)=>{
 const result=Bun.spawnSync([exe,...args,'--help'])
 if(!result.success)throw Error(result.stderr.toString())
 return result.stdout.toString().replaceAll('\r','')
}
let commands=''
for(const group of ['docs','agents','skills']){
 const names=[...help(group).split('Available Commands:')[1].split('Flags:')[0].matchAll(/^  ([\w-]+)\s+(.+)$/gm)]
 if(!names.length)throw Error('Missing '+group)
 commands+='<h2>ogt '+group+'</h2>'
 for(const [,name,summary] of names){
  const text=help(group,name).split('Usage:').at(-1).trim(), id=group+'-'+name
  const title='ogt '+group+' '+name
  commands+=`<details id="${id}"><summary><code>${title}</code> ${escape(summary)}</summary><pre>${escape(text)}</pre></details>`
  entries.push({title,group:'Commands',url:base+'ogt/#'+id,keywords:summary+' '+text})
 }
}
page('ogt/','OGT commands','Reference',intro('OpenGameTools','Command reference','Expand a command to see its syntax and flags. Set --root to the directory containing docs/.')+`<p>${link(repo+'/tree/'+version+'/tools','Go source')} &nbsp; · &nbsp; ${link(source+'tools/cmd/main.go','Entry point')} &nbsp; · &nbsp; ${link('#build','Build instructions')}</p>`+commands+'<section class="prose" id="build">'+markdown(read('OGT.md').replace(/^# .*/,'').trimStart().split('\n').slice(1).join('\n'),'OGT.md')+'</section>','build Go modules source checks tests')
const example=read('examples/README.md').replace(/^# .*/,'')
let i=0, toc=[]
const rendered=markdown(example,'examples/README.md').replace(/<h2>(.*?)<\/h2>/g,(_,t)=>{
 const id=['bookmark','library','claim','lease','dotfiles'][i++]
 toc.push(link('#'+id,t.replace(/^\d\. /,'')))
 entries.push({title:t,group:'Examples',url:base+'examples/#'+id,keywords:example.split(/^## /m)[i]||''})
 return '<h2 id="'+id+'">'+t+'</h2>'
})
page('examples/','Worked examples','Examples',intro('Board walkthrough','Worked examples','Practice in a disposable workspace. Start with the setup below before running individual exercises.')+'<div class="toc">'+toc.join('')+'</div><div class="prose">'+rendered+'</div>','workflow dotfiles lifecycle sandbox markers recovery')
const downloads=[['windows-amd64.zip','Windows','x64','ZIP'],['linux-amd64.tar.gz','Linux','x64','TAR.GZ'],['darwin-arm64.tar.gz','macOS','Apple Silicon','TAR.GZ']]
page('downloads/','Download OGT','Downloads',intro('OpenGameTools  /  '+version,'Download OGT','Choose your platform. Each archive contains the CLI, four practice boards, review roles and a quick start.')+'<div class="grid">'+downloads.map(([file,os,arch,fmt])=>`<article class="card"><h2>${os}</h2><p>${arch} · ${fmt}<br>${os==='macOS'?'Cross-compiled only · Unsigned':'Tested on '+os+(os==='Linux'?' under WSL':'')}</p>${link(assets+'ogt-'+version+'-'+file,'Download for '+os,'primary')}</article>`).join('')+'</div><section class="prose"><h2>Verify the archive</h2><p>'+link(assets+'SHA256SUMS.txt','SHA-256 checksums')+' · '+link(releases+'tag/'+version,'Release notes')+' · '+link(repo+'/tree/'+version+'/tools','Go source')+'</p><p>Compare the checksum for your file before extracting. Use <code>Get-FileHash</code> in PowerShell, <code>sha256sum</code> on Linux or <code>shasum -a 256</code> on macOS. The macOS binary has not been run or notarized.</p><h2>Try the sample workspace</h2><p>Open a terminal in the extracted folder. On Windows, use <code>./ogt.exe</code> in place of <code>./ogt</code>.</p>'+copy('version','./ogt --version')+copy('sample board','./ogt docs todo --root examples --recursive --all')+'<p>'+link(base+'ogt/#build','Build from source')+'</p></section>','Windows Linux macOS Apple Silicon checksums SHA256')
for(const {url,title,html} of pages){
 const dir=out+'/'+url
 if(!fs.existsSync(dir))fs.mkdirSync(dir,{recursive:true})
 const nav=[
  ['skills','Skills','skills_tree'],['agents','Agents','npcs'],
  ['ogt','OGT commands','abilities'],['examples','Examples','scenarios'],
  ['downloads','Downloads','chest']
 ].map(([id,name,image])=>`<a href="${base+id}/" ${url.startsWith(id+'/')?'aria-current="page"':''}>${art(image,56)}<span>${id==='ogt'?'OGT<b> commands</b>':name}</span></a>`).join('')
 const search=`<div class="search">${art('search',42)}<input type="search" id="query" aria-label="Search documentation" placeholder="Search the docs" autocomplete="off"><kbd>/</kbd></div>`
 const masthead=`<div class="mast"><video id="camp" muted playsinline loop aria-hidden="true" poster="${base}brand/camp-poster.webp" data-src="${base}brand/camp-loop.mp4"></video><button type="button" id="motion" hidden>Play animation</button><div class="wrap"><div><h1>ORC Docs</h1><p>We use these tools to build ${link(orc,'OpenRollClient')}.<br>Use them in your project, too.</p></div></div></div>`
 fs.writeFileSync(dir+'/index.html',`<!doctype html>
<html lang="en"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${title} · OpenRollClient</title>
<link rel="preconnect" href="https://cdn.openrollclient.com">
<link rel="icon" href="${base}brand/orc.webp">
<link rel="stylesheet" href="${base}style.css?v=5">
<script defer src="${base}app.js?v=3"></script></head>
<body><a class="skip" href="#main">Skip to content</a>
<header><div class="wrap bar">
 <a class="brand" href="${base}"><img src="${base}brand/orc.webp" width="46" height="46" alt="">OpenRollClient <span>Docs</span></a>
 ${search}${link(repo,'GitHub','github')}
</div></header>
${url?'':masthead}
<div class="wrap desk">
 <aside><nav aria-label="Documentation">${nav}</nav>
 <div class="edition">${art('inventory',84)}<div><strong>OpenGameTools</strong><br>${link(releases+'tag/'+version,'Release '+version)}</div></div>
 ${link(base+'downloads/','Download OGT','primary')}
 </aside>
 <main id="main"><div id="results" hidden></div><div id="content">${html}</div></main>
</div>
${showcase}
<div id="status" role="status"></div>
<footer class="wrap">${link(base,'OpenRollClient Docs')} ${link(repo+'/tree/'+version+'/tools','OGT source')} ${link(repo,'GitHub')}</footer>
</body></html>`)
}
fs.writeFileSync(out+'/search.json',JSON.stringify(entries))
console.log(pages.length,'pages',entries.length,'search entries')
