import fs from 'node:fs'
import path from 'node:path'
import {execFileSync} from 'node:child_process'
import {marked} from 'marked'
import {parse} from 'yaml'

const base='/orc-docs/', repo='https://github.com/OpenRollClient/orc-docs', version='v0.1.0'
const source=repo+'/blob/'+version+'/', releases=repo+'/releases/', assets=releases+'download/'+version+'/'
const read=p=>fs.readFileSync('../'+p,'utf8').replaceAll('\r','')
const escape=s=>s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
const out='../.tmp/pages'
if(fs.existsSync(out))throw Error('Build into a fresh .tmp/pages directory')
fs.mkdirSync(out,{recursive:true})
for(const f of ['brand','style.css','app.js','atlas.svg'])fs.cpSync(f,out+'/'+f,{recursive:true})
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
const copy=(id,cmd)=>`<div class="shell"><code tabindex="0">${escape(cmd)}</code><button class="copy" type="button" aria-label="Copy command for ${id}"><svg aria-hidden="true" width="17" height="17" viewBox="0 0 24 24"><rect x="8" y="8" width="13" height="14" rx="2"/><path d="M15 5V4a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h1"/></svg><span>Copy</span></button></div>`
const icons={
 'orc-docs':'M12 6Q6 2 2 5V19Q6 16 12 20Q18 16 22 19V5Q18 2 12 6V20',
 'ogt-cli':'M3 4H21V20H3ZM7 9L10 12L7 15M13 15H17',
 'orc-code-rules':'M12 2L21 6V11Q21 18 12 22Q3 18 3 11V6ZM8 12L11 15L16 9',
 'orc-core-dev':'M12 2L21 7V17L12 22L3 17V7ZM3 7L12 12L21 7M12 12V22',
 'orc-front-dev':'M2 4H22V20H2ZM2 9H22M9 9V20',
 'orc-back-dev':'M3 3H21V10H3ZM3 14H21V21H3ZM7 6V7M7 17V18',
 'ast-grep':'M15 15L22 22M17 10A7 7 0 1 1 3 10A7 7 0 1 1 17 10M7 10H13M10 7V13',
 'ast-grep-outline':'M3 3H9V9H3ZM6 9V19H13M6 13H13M13 10H21V15H13ZM13 17H21V22H13Z',
 jq:'M9 3H7Q5 3 5 6V9L2 12L5 15V18Q5 21 7 21H9M15 3H17Q19 3 19 6V9L22 12L19 15V18Q19 21 17 21H15',
 agent:'M12 3L21 8V16L12 21L3 16V8ZM7 11H17V14H7Z'
}
const glyph=id=>`<svg class="glyph" aria-hidden="true" viewBox="0 0 24 24"><path d="${icons[id]||icons.agent}"/></svg>`
const intro=(label,title,text)=>`<div class="intro"><div class="eyebrow">${label}</div><h1>${title}</h1><p>${text}</p></div>`
const groups={}
for(const kind of ['Skills','Agents']){
 const skill=kind==='Skills',dir=skill?'skills':'docs/agents'
 const ids=skill?Object.keys(icons).slice(0,-1):['docs-board-verifier','orc-test-auditor','rules-compliance-reviewer']
 const cards=[]
 for(const id of ids){
  const file=dir+'/'+id+'/'+(skill?'SKILL':'AGENT')+'.md'
  const [,header,body]=read(file).match(/^---\n([\s\S]*?)\n---\n([\s\S]*)/)
  const meta=parse(header), desc=meta.description.trim()
  if(meta.name!==id)throw Error(file)
  const route=kind.toLowerCase()+'/'+id+'/'
  const short={'orc-docs':'Plan features, write task cards and manage a Git-backed board.','ast-grep':'Find patterns in code with structural queries and reusable rules.','ast-grep-outline':'Explore files, imports and symbols before reading a full codebase.','jq':'Select, transform and filter JSON from the command line.'}[id]||desc.split('. ')[0].replace(/\.$/,'')+'.'
  const install=skill?copy(id,'npx skills add OpenRollClient/orc-docs --skill '+id):''
  cards.push(`<article class="card"><a href="${base+route}">${glyph(id)}<h3>${id}</h3><span aria-hidden="true">↗</span></a><p>${escape(short)}</p>${install}</article>`)
  page(route,id,kind,`<section class="detail">${link(base+kind.toLowerCase()+'/','← All '+kind.toLowerCase(),'back')}${intro(kind.slice(0,-1),id,escape(desc))}${install||'<p>Read-only role · '+meta.steps+' steps · '+meta.tools.join(', ')+'</p>'}<p>${link(source+file,'View '+path.basename(file)+' on GitHub ↗')}</p><div class="prose">${markdown(body.replace(/^\s*# [^\n]+/,'').replace(/^# /gm,'## '),file)}</div></section>`,desc+' '+body)
 }
 groups[kind]=`<div class="grid">${cards.join('')}</div>`
 page(kind.toLowerCase()+'/',kind,kind,intro('Catalog',kind,skill?'Copy a command into your project terminal. Choose a target in the installer and review the files it adds.':'Explore the review roles. Read each definition before generating local agent files.')+groups[kind]+(skill?'<h2>List every skill</h2>'+copy('discovery','npx skills add OpenRollClient/orc-docs --list'):'<p>'+link(base+'ogt/#build','How to preview generated agent files →')+'</p>'))
}
const hero=`<section class="hero"><div class="eyebrow">OpenRollClient &nbsp; / &nbsp; Developer tools</div><h1>ORC Docs</h1><p>Plan work in Git, install a skill or inspect a task board with OpenGameTools.</p><div class="actions">${link(base+'downloads/','↓ &nbsp; Download OGT','primary')}${link(base+'examples/','Explore examples →','secondary')}</div></section>`
page('','ORC Docs','Home',hero+'<div class="heading"><h2>Skills <small>9</small></h2>'+link(base+'skills/','Installation guide →')+'</div>'+groups.Skills+'<div class="heading"><h2>Agents <small>3</small></h2>'+link(base+'agents/','Browse agents →')+'</div>'+groups.Agents)
const exe=process.platform==='win32'?'../.tmp/ogt.exe':'../.tmp/ogt'
const help=(...args)=>execFileSync(exe,[...args,'--help'],{encoding:'utf8'}).replaceAll('\r','')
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
page('ogt/','OGT commands','Reference',intro('OpenGameTools','Command reference','Expand a command to see its syntax and flags. Set --root to the directory containing docs/.')+`<p>${link(repo+'/tree/'+version+'/tools','Go source ↗')} &nbsp; · &nbsp; ${link(source+'tools/cmd/main.go','Entry point ↗')} &nbsp; · &nbsp; ${link('#build','Build instructions ↓')}</p>`+commands+'<section class="prose" id="build">'+markdown(read('OGT.md').replace(/^# .*/,'').trimStart().split('\n').slice(1).join('\n'),'OGT.md')+'</section>','build Go modules source checks tests')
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
page('downloads/','Download OGT','Downloads',intro('OpenGameTools  /  '+version,'Download OGT','Choose your platform. Each archive contains the CLI, four practice boards, review roles and a quick start.')+'<div class="grid">'+downloads.map(([file,os,arch,fmt])=>`<article class="card"><h2>${os}</h2><p>${arch} · ${fmt}<br>${os==='macOS'?'Cross-compiled only · Unsigned':'Tested on '+os+(os==='Linux'?' under WSL':'')}</p>${link(assets+'ogt-'+version+'-'+file,'↓ Download for '+os,'primary')}</article>`).join('')+'</div><section class="prose"><h2>Verify the archive</h2><p>'+link(assets+'SHA256SUMS.txt','SHA-256 checksums')+' · '+link(releases+'tag/'+version,'Release notes ↗')+' · '+link(repo+'/tree/'+version+'/tools','Go source ↗')+'</p><p>Compare the checksum for your file before extracting. Use <code>Get-FileHash</code> in PowerShell, <code>sha256sum</code> on Linux or <code>shasum -a 256</code> on macOS. The macOS binary has not been run or notarized.</p><h2>Try the sample workspace</h2><p>Open a terminal in the extracted folder. On Windows, use <code>./ogt.exe</code> in place of <code>./ogt</code>.</p>'+copy('version','./ogt --version')+copy('sample board','./ogt docs todo --root examples --recursive --all')+'<p>'+link(base+'ogt/#build','Build from source →')+'</p></section>','Windows Linux macOS Apple Silicon checksums SHA256')
for(const {url,title,html} of pages){
 const dir=out+'/'+url
 fs.mkdirSync(dir,{recursive:true})
 const nav=[['skills','Skills'],['agents','Agents'],['ogt','OGT commands'],['examples','Examples'],['downloads','Downloads']].map(([id,name])=>`<a href="${base+id}/" ${url.startsWith(id+'/')?'aria-current="page"':''}>${name}</a>`).join('')
 fs.writeFileSync(dir+'/index.html',`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>${title} · OpenRollClient</title><link rel="icon" href="${base}brand/orc.webp"><link rel="stylesheet" href="${base}style.css"><script defer src="${base}app.js"></script></head>
 <body><a class="skip" href="#main">Skip to content</a><header><div class="wrap bar"><a class="brand" href="${base}"><img src="${base}brand/orc.webp" width="38" height="38" alt="">OpenRollClient <span>Docs</span></a><nav aria-label="Documentation">${nav}</nav>${link(repo,'GitHub ↗','github')}</div></header>
 <main id="main" class="wrap"><div class="search"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7"/><path d="M15 15L22 22"/></svg><input type="search" id="query" aria-label="Search documentation" placeholder="Search skills, agents, commands and examples" autocomplete="off"><kbd>/</kbd></div><div id="results" hidden></div><div id="content">${html}</div></main><div id="status" role="status"></div><footer class="wrap">OpenRollClient · ORC Docs ${link(repo,'GitHub ↗')} ${link(base+'brand/outfit-license.txt','Outfit license')}</footer></body></html>`)
}
fs.writeFileSync(out+'/search.json',JSON.stringify(entries))
console.log(pages.length,'pages',entries.length,'search entries')
