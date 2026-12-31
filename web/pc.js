(() => {
  'use strict';
  const $=id=>document.getElementById(id);
  let enabled=false, image='', monitor=false, step=null, pending=null, version=0;
  const isPointer=()=>['click','double'].includes(step?.action);
  const tell=text=>{$('pcStatus').textContent=text;};
  function setBusy(on){
    $('pickFile').disabled=$('pcPlan').disabled=$('capturePC').disabled=on||!enabled;
    $('discardPC').disabled=on||!image;
    $('pcApply').disabled=on;
    $('pcCancel').disabled=!on;
  }
  function clearPlan(){
    version++;
    if(pending)pending.abort();
    pending=null;step=null;
    $('pcReview').hidden=$('pcTarget').hidden=true;
    $('pcSummary').textContent=$('pcDetails').textContent='';
    setBusy(false);
  }
  function discard(){
    image='';monitor=false;
    $('pcImage').removeAttribute('src');
    $('pcShot').hidden=true;
    clearPlan();
  }
  const cancelled=()=>{clearPlan();tell('Действие отменено.');};
  const forgetFile=()=>{
    $('pcFile').value=$('fileExcerpt').value=$('fileInfo').textContent='';
    $('filePanel').hidden=$('dropFile').hidden=true;
  };
  $('pickFile').onclick=()=>$('pcFile').click();
  $('dropFile').onclick=()=>{forgetFile();cancelled();};
  $('fileExcerpt').oninput=()=>clearPlan();
  $('pcFile').onchange=async()=>{
    const f=$('pcFile').files[0];
    if(!f)return;
    clearPlan();forgetFile();
    const id=version;
    try{
      const contents=await f.slice(0,16384).text();
      if(id!==version)return;
      if(contents.includes('\0')||contents.includes('\uFFFD'))throw new Error();
      $('fileExcerpt').value=contents.slice(0,2400);
      $('fileInfo').textContent=f.name+(contents.length>2400?' · показаны первые 2400 символов':'');
      $('filePanel').hidden=$('dropFile').hidden=false;
      tell('Проверь видимый фрагмент перед отправкой.');
    }catch(_){tell('Выбери текстовый файл в UTF-8.');}
  };
  $('pcSave').onclick=async()=>{
    const text=step?.summary;
    if(!text)return;
    try {
      const file=await window.showSaveFilePicker({suggestedName:'Jarvis.txt',types:[{description:'Текст UTF-8',accept:{'text/plain':['.txt']}}]});
      const stream=await file.createWritable();
      await stream.write(text);await stream.close();
      tell('Ответ сохранён.');
    }catch(e){if(e.name!=='AbortError')tell('Не удалось сохранить ответ. Проверь доступ к папке.');}
  };
  async function request(name,body,ctrl){
    const res=await fetch('/api/pc/'+name,{method:'POST',headers:{'Content-Type':'application/json','X-Jarvis-PC':'interactive'},body:JSON.stringify(body),signal:ctrl.signal});
    const data=await res.json();
    if(!res.ok)throw new Error(data.error||'Не удалось выполнить запрос.');
    return data;
  }
  $('capturePC').onclick=async()=>{
    discard();
    const id=version;
    setBusy(true);
    let stream;
    try{
      stream=await navigator.mediaDevices.getDisplayMedia({video:{displaySurface:'monitor'},audio:false});
      if(id!==version)return;
      const video=document.createElement('video');
      video.muted=true;video.srcObject=stream;
      await video.play();
      await new Promise(resolve=>setTimeout(resolve,300));
      if(id!==version)return;
      const track=stream.getVideoTracks()[0];
      if(!track || track.readyState!=='live'||!video.videoWidth)throw new Error();
      monitor=track.getSettings().displaySurface==='monitor';
      const scale=Math.min(1,1280/Math.max(video.videoWidth,video.videoHeight));
      const canvas=document.createElement('canvas');
      canvas.width=Math.round(video.videoWidth*scale);
      canvas.height=Math.round(video.videoHeight*scale);
      canvas.getContext('2d').drawImage(video,0,0,canvas.width,canvas.height);
      const url=canvas.toDataURL('image/jpeg',0.88);
      image=url.split(',')[1];
      $('pcImage').src=url;
      $('pcShot').hidden=false;
      tell('Проверь снимок. Он попадёт в локальную модель только после нажатия «Предложить действие».');
    }catch(_){if(id===version)tell('Снимок отменён или захват экрана недоступен.');}
    finally{if(stream)stream.getTracks().forEach(track=>track.stop());if(id===version)setBusy(false);}
  };
  $('discardPC').onclick=()=>{discard();tell('Снимок убран.');};
  $('pcCancel').onclick=cancelled;
  $('pcTask').oninput=()=>{clearPlan();tell('Предложение нужно подтвердить отдельно.');};
  function drawPlan(){
    const titles={open:'Открыть программу',type:'Ввести текст',key:'Нажать клавишу',click:'Щелчок',double:'Двойной щелчок'};
    $('pcReview').hidden=false;
    $('pcSummary').textContent=step.summary;
    $('pcApply').hidden=!(step.action in titles)||(isPointer()&&!monitor);
    $('pcDetails').textContent=step.action in titles ? titles[step.action]+' · '+(isPointer()?('X '+step.x/10+'%, Y '+step.y/10+'%'):step.value):'';
    if(isPointer()){
      $('pcTarget').hidden=false;
      $('pcTarget').style.left=step.x/10+'%';
      $('pcTarget').style.top=step.y/10+'%';
    }
    tell(isPointer() ? monitor ? 'Проверь точку на основном мониторе. Нажми на снимок, чтобы её уточнить.' : 'Для щелчков выбери весь основной экран.' :
      step.action==='explain'?'Ответ модели':'Проверь действие ниже. До подтверждения ничего не выполняется.');
  }
  $('pcImage').onclick=e=>{
    if(!isPointer()||pending)return;
    const r=e.target.getBoundingClientRect();
    step.x=Math.round((e.clientX-r.left)*1000/r.width);
    step.y=Math.round((e.clientY-r.top)*1000/r.height);
    drawPlan();
  };
  $('pcPlan').onclick=async()=>{
    const task=$('pcTask').value.trim();
    if(!task){tell('Опиши, что нужно сделать.');return;}
    clearPlan();
    const id=version,ctrl=new AbortController();
    pending=ctrl;setBusy(true);tell('Локальная модель обрабатывает задачу…');
    try{
      const plan=await request('plan',{task,image,excerpt:$('fileExcerpt').value},ctrl);
      if(id===version){step=plan;drawPlan();}
    }catch(e){if(id===version)tell(e.message);}
    finally{if(id===version){pending=null;setBusy(false);}}
  };
  $('pcApply').onclick=async()=>{
    if(!step||pending||!enabled||$('pcApply').hidden)return;
    const id=version, ctrl=new AbortController();
    pending=ctrl;setBusy(true);
    try{
      if(step.action!=='open'){
        for(let n=5;n>0;n--){
          if(id!==version)return;
          tell('Переключись на нужное окно. Подтверждение через '+n+' с.');
          await new Promise(resolve=>setTimeout(resolve,1000));
        }
      }
      if(id!==version)return;
      tell('Проверь действие в окне Windows.');
      await request('apply',step,ctrl);
      if(id===version){discard();tell('Действие выполнено. Для нового шага проверь результат.');}
    }catch(e){if(id===version){clearPlan();tell(e.message);}}
  };
  window.JarvisPC={
    cancel:cancelled,
    show(open,allowed){
      enabled=Boolean(open&&allowed);
      $('pc').hidden=!open;
      discard();
      if(!open){$('pcTask').value='';forgetFile();return;}
      window.scrollTo(0,0);
      tell(enabled?'Доступ в пределах прав пользователя Windows. Каждое действие требует подтверждения.':'Сначала выбери локальную Qwen 3.5 4B или 9B в настройках модели.');
    }
  };
})();
