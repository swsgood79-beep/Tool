(()=>{'use strict';const meta=document.getElementById('alpha-design');if(!meta||meta.dataset.role!=='admin')return;
function update(){
 for(const card of document.querySelectorAll('.admin-project[data-project],.calendar-order[data-project]')){
  if(card.querySelector('.shipping-photo-early-button'))continue;
  const id=card.dataset.project;if(!/^\d+$/.test(id))continue;
  const footer=card.querySelector('.e-admin-footer')||(document.documentElement.dataset.alphaDesign==='modern'&&card.matches('.admin-project')?null:card.querySelector('.project-actions'))||(!card.matches('.admin-project')?card.querySelector('a[href*="/inspection"]')?.parentElement:null);
  if(!footer)continue;
  const a=document.createElement('a');a.className='shipping-photo-early-button';a.href='/shipping-photo-admin/'+id;a.textContent='출하사진·파일 추가';a.addEventListener('click',e=>e.stopPropagation());footer.classList.add('shipping-photo-admin-footer');footer.append(a);
 }
}
let queued=false;new MutationObserver(()=>{if(queued)return;queued=true;requestAnimationFrame(()=>{queued=false;update()})}).observe(document.body,{subtree:true,childList:true});update();
})();
