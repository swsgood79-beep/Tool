(()=>{
 const box=document.querySelector('.shipping-robots[data-robot-url]');
 if(!box)return;
 const view=box.querySelector('[aria-live]');
 function el(tag,text){const n=document.createElement(tag);n.textContent=text;return n}
 async function load(){
  view.textContent='품번 조회 중…';
  try{
   const response=await fetch(box.dataset.robotUrl,{cache:'no-store',redirect:'error'});
   if(!response.ok)throw Error();
   const data=await response.json();
   if(data.message){view.textContent=data.message;return}
   const table=document.createElement('table');
   const head=table.createTHead().insertRow();
   head.append(el('th','로봇 품번'),el('th','수주수량'));
   const body=table.createTBody();
   for(const row of data.items)body.insertRow().append(el('td',row.item),el('td',row.quantity.toLocaleString('ko-KR')+'대'));
   view.replaceChildren(table,el('strong',data.items.length+'개 품번 · 총 '+data.total.toLocaleString('ko-KR')+'대'));
  }catch{
   const retry=el('button','다시 조회');retry.type='button';retry.onclick=load;
   view.replaceChildren('ERP 조회 실패　',retry);
  }
 }
 load();
})();
