const byId=id=>document.getElementById(id)
const query=byId('query'),results=byId('results'),content=byId('content'),statusBox=byId('status')
let timer
function announce(text){
 clearTimeout(timer)
 statusBox.textContent=text
 timer=setTimeout(()=>{statusBox.textContent=''},3000)
}
for(const button of document.querySelectorAll('.copy')){
 button.addEventListener('click',async()=>{
  const code=button.previousElementSibling
  try{
   await navigator.clipboard.writeText(code.textContent)
   button.querySelector('span').textContent='Copied!'
   announce('Command copied')
   setTimeout(()=>{button.querySelector('span').textContent='Copy'},2200)
  }catch{
   code.focus()
   const range=document.createRange()
   range.selectNodeContents(code)
   const selection=window.getSelection()
   selection.removeAllRanges()
   selection.addRange(range)
   announce('Command selected. Press Ctrl+C or ⌘C, or use Copy.')
  }
 })
}
const data=fetch('/orc-docs/search.json').then(r=>r.json()).catch(()=>null)
async function search(){
 const text=query.value.toLowerCase().trim()
 content.hidden=!!text
 results.hidden=!text
 if(!text)return
 const list=await data
 if(query.value.toLowerCase().trim()!==text)return
 if(!list){results.textContent='Search unavailable. Clear the search to browse the catalog.';return}
 const terms=text.split(/\s+/)
 const hits=list.filter(e=>terms.every(t=>(e.title+' '+e.group+' '+e.keywords).toLowerCase().includes(t)))
 hits.sort((a,b)=>Number(b.title.toLowerCase().includes(text))-Number(a.title.toLowerCase().includes(text)))
 const h=document.createElement('h2')
 h.setAttribute('role','status')
 h.textContent=hits.length?hits.length+(hits.length===1?' result':' results'):'No results. Try “claim” or “skills”.'
 results.replaceChildren(h)
 for(const item of hits){
  const a=document.createElement('a'),tag=document.createElement('small')
  a.href=item.url
  tag.textContent=item.group
  a.append(tag,document.createTextNode(item.title))
  a.addEventListener('click',()=>{query.value='';search();setTimeout(reveal,0)})
  results.append(a)
 }
}
query.addEventListener('input',search)
document.addEventListener('keydown',e=>{
 if(e.key==='/'&&e.target!==query&&!e.ctrlKey&&!e.altKey&&!e.metaKey){e.preventDefault();query.focus()}
 if(e.key==='Escape'){query.value='';search();query.blur()}
 if(e.target===query&&e.key==='Enter'&&!results.hidden)results.querySelector('a')?.click()
})
function reveal(){
 const target=byId(location.hash.slice(1))
 if(target?.tagName==='DETAILS'){target.open=true;target.scrollIntoView()}
}
window.addEventListener('hashchange',reveal)
window.addEventListener('pageshow',()=>{search();reveal()})
for(const table of document.querySelectorAll('table')){
 const box=document.createElement('div')
 box.className='table'
 box.tabIndex=0
 table.before(box)
 box.append(table)
}

const camp=byId('camp')
if(camp){
 const button=byId('motion')
 const reduced=matchMedia('(prefers-reduced-motion: reduce)')
 let enabled=!reduced.matches
 function label(){
  button.textContent=camp.paused?'Play animation':'Pause animation'
 }
 function sync(){
  if(!enabled||document.hidden||!results.hidden){
   camp.pause()
   return
  }
  if(!camp.src) camp.src=camp.dataset.src
  camp.play().catch(label)
 }
 button.hidden=false
 button.addEventListener('click',()=>{enabled=camp.paused;sync()})
 camp.addEventListener('play',label)
 camp.addEventListener('pause',label)
 camp.addEventListener('error',()=>{button.hidden=true;camp.style.background='center / cover url("'+camp.poster+'")'})
 reduced.addEventListener('change',()=>{enabled=!reduced.matches;sync()})
 document.addEventListener('visibilitychange',sync)
 new MutationObserver(sync).observe(results,{attributes:true,attributeFilter:['hidden']})
 sync()
}
