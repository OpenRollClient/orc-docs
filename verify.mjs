import fs from 'node:fs'
import {join} from 'node:path'
import {tmpdir} from 'node:os'
import {execFileSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import assert from 'node:assert/strict'

const version='v0.1.0', repo='OpenRollClient/orc-docs'
const root=process.cwd(), tmp=fs.mkdtempSync(join(tmpdir(),'ogt-check-'))
const run=(cwd,cmd,args,env={})=>execFileSync(cmd,args,{cwd,env:{...process.env,GOWORK:'off',GOFLAGS:'',CGO_ENABLED:'0',...env},stdio:'pipe',encoding:'utf8',maxBuffer:16000000}).trim()
const git=(...args)=>run(root,'git',args)
const digest=file=>createHash('sha256').update(fs.readFileSync(file)).digest('hex')
const files=d=>fs.readdirSync(d,{recursive:true}).filter(f=>fs.statSync(join(d,f)).isFile()).map(f=>f.replaceAll('\\','/')).sort()
function trace(){
 assert.equal(git('rev-parse',version+'^{commit}'),'d148d7d2182d9d4e989ae551c840a80071d53bab','Release tag drift')
 assert.equal(git('diff','--name-only','HEAD','--','tools','skills','docs/agents','docs/rules','examples'),'','Commit inputs before verifying')
 assert.equal(git('diff','--name-only',version,'HEAD','--','tools','skills','docs/agents','docs/rules','examples',':(exclude)examples/campaign-board.png'),'','Release inputs diverged from the reviewed tag')
 const map=JSON.parse(fs.readFileSync('sources.json'))
 const list=git('ls-files','tools','skills','docs/agents').split(/\r?\n/).sort()
 assert.deepEqual(list,Object.keys(map).sort())
 for(const file of list){
  const {source,canonical,published}=map[file]
  assert.equal(digest(file),published,'Public drift: '+file)
  if(process.env.ORC_SOURCE)assert.equal(digest(join(process.env.ORC_SOURCE,source)),canonical,'Canonical drift: '+file)
 }
 console.log(list.length,'files verified',process.env.ORC_SOURCE?'against ORC':'against public lock only')
}
function snapshot(ref){
 const dest=join(tmp,ref), archive=dest+'.tar'
 fs.mkdirSync(dest)
 git('-c','core.autocrlf=false','archive','--format=tar','-o',archive,ref,'tools','examples','docs/agents','docs/rules')
 run(dest,'tar',['-xf',archive])
 return dest
}
function check(){
 trace()
 assert.match(run(root,'go',['version']),/go1\.27\.3 /)
 const head=snapshot('HEAD'),tag=snapshot(version)
 for(const d of ['tools','tools/markdown-kanban']){
  run(join(head,d),'go',['mod','verify'])
  run(join(head,d),'go',['test','-count=1','./...'])
 }
 console.log('Both Go modules passed')
 const exe=join(tmp,process.platform==='win32'?'ogt.exe':'ogt')
 run(join(head,'tools'),'go',['build','-trimpath','-buildvcs=false','-o',exe,'./cmd'])
 examples(head,exe)
 if(!process.argv.includes('--release'))return
 const dl=join(tmp,'downloads')
 fs.mkdirSync(dl)
 run(dl,'gh',['release','download',version,'-R',repo])
 const sums=fs.readFileSync(join(dl,'SHA256SUMS.txt'),'utf8').trim().split(/\r?\n/)
 assert.deepEqual(sums.sort(),fs.readFileSync('release.sha256','utf8').trim().split(/\r?\n/).sort())
 for(const platform of ['windows-amd64','linux-amd64','darwin-arm64']){
  const [os,arch]=platform.split('-'), win=os==='windows'
  const base='ogt-'+version+'-'+platform, name=base+(win?'.zip':'.tar.gz')
  const archive=join(dl,name),sha=digest(archive)
  assert(sums.includes(sha+'  '+name))
  const bin=win?'ogt.exe':'ogt'
  const data=files(tag).filter(f=>!f.startsWith('tools/'))
  const expected=[...data,bin,'START.txt'].sort()
  const zip=win&&process.platform!=='win32'
  const entries=(zip?run(dl,'unzip',['-Z1',archive]):run(dl,'tar',['-tf',archive])).split(/\r?\n/).sort()
  assert.deepEqual(entries,expected.map(f=>base+'/'+f))
  if(zip)run(dl,'unzip',['-q',archive]);else run(dl,'tar',['-xf',archive])
  const dir=join(dl,base)
  for(const file of data)assert.equal(digest(join(dir,file)),digest(join(tag,file)),file)
  assert(fs.readFileSync(join(dir,'START.txt'),'utf8').includes(version+' | '+platform))
  const actual=digest(join(dir,bin))
  for(const tree of [tag,head]){
   const out=join(tmp,platform+'.bin')
   run(join(tree,'tools'),'go',['build','-trimpath','-buildvcs=false','-ldflags','-s -w -X main.Version='+version,'-o',out,'./cmd'],{GOOS:os,GOARCH:arch})
   assert.equal(digest(out),actual,platform+' binary drift')
  }
  console.log(name,sha,'binary',actual)
 }
}
function examples(dir,exe){
 const lab=join(dir,'examples')
 for(const name of ['agents','rules'])fs.cpSync(join(dir,'docs',name),join(lab,'docs',name),{recursive:true})
 run(lab,'git',['init','-q'])
 const docs=(...args)=>run(lab,exe,['docs',...args,'--root','.'])
 const counts=()=>JSON.parse(docs('board','--json')).counts
 assert.equal(counts().tasks,7)
 assert.equal(counts().epics,4)
 docs('references','--strict')
 docs('guard','--structure')
 assert.match(docs('resolve-ref','<task>/save-page/task.md'),/save-page/)
 const draft='reading/bookmarks/.todo/draft/save-page'
 const task=join(lab,'docs',draft,'task.md')
 fs.writeFileSync(task,fs.readFileSync(task,'utf8').replaceAll('[ ]','[x]'))
 docs('goals','--path',draft,'--write')
 fs.unlinkSync(join(lab,'docs',draft,'.needs.human.approval'))
 for(const state of ['pending','in-progress','done-in-review','done','done-and-shipped']){
  const approval=['pending','done','done-and-shipped'].includes(state)?['--approved']:[]
  docs('move','--path','reading/bookmarks','--task','save-page','--to',state,...approval,'--write')
  assert(fs.existsSync(join(lab,'docs/reading/bookmarks/.todo',state,'save-page/.goals.02.02')))
 }
 assert.equal(fs.readFileSync(join(lab,'docs/project/release/ship-log.jsonl'),'utf8').trim().split('\n').length,1)
 const blocked='library/returns/.todo/blocked/night-return'
 docs('chat','--path',blocked,'--append','--agent','human','--type','answer','--slug','cutoff','--body','Midnight starts the next day.')
 for(const marker of ['.questions.docs-board-verifier.human.cutoff','.needs.human.cutoff','.needs.agent.docs-board-verifier.check-links','.needs.action.confirm-hours']){
  fs.unlinkSync(join(lab,'docs',blocked,marker))
 }
 fs.unlinkSync(join(lab,'docs/library/returns/human-report.md'))
 docs('move','--path','library/returns','--task','night-return','--to','pending','--write')
 assert.equal(counts().byStatus.blocked,0)
 docs('claims','--reap','--write')
 const p='editing/glossary/.todo/pending/terms'
 const q='editing/glossary/.todo/pending/cross-links'
 const release=(path,id)=>docs('release','--path',path,'--agent','docs-board-verifier','--run-id',id,'--write')
 release(p,'demo-run')
 docs('claim','--path',p,'--swarm','lease.json','--write')
 fs.writeFileSync(join(lab,'second.json'),fs.readFileSync(join(lab,'lease.json'),'utf8').replaceAll('demo-','second-'))
 const compete=()=>docs('claim','--path',q,'--swarm','second.json','--write')
 assert.throws(compete,/conflicting reservation/i)
 release(p,'demo-run')
 compete()
 release(q,'second-run')
 docs('guard','--structure','--strict')
 console.log('Four boards, resolution and lock recovery passed')
}
try{check()}finally{fs.rmSync(tmp,{recursive:true,force:true})}
