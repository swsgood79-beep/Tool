'use strict';
const fs = require('node:fs'), assert = require('node:assert/strict'), vm = require('node:vm');
const file = fs.readFileSync('extras/parts-counter-v283.js', 'utf8');
const start = file.indexOf("'use strict'"), stop = file.indexOf('/**', file.indexOf('function computeResult()'));
assert(start > 0 && stop > start);
const source = file.slice(start, stop);

// Exercise the shipped estimator, without the DOM or Three.js. Each invocation
// gets a fresh closure so the repeatability test cannot reuse memoized results.
function engine(trace = false) {
  let body = source;
  if (trace) {
    // Observe each winning placement once, before its footprint updates the bed.
    const settle = /for\s*\(let j\s*=\s*0;\s*j\s*<\s*chosen\.offsets\.length;\s*j\+\+\)\s*\{/;
    assert.match(body, settle);
    body = body.replace(settle, '(placements[rep] ??= []).push([k,start,best]); $&');
  }
  return vm.runInThisContext(`(function(){
    ${body}
    let sample = null, placements;
    const trials = [];
    ${trace ? `const rawTrial = trialPour;
      trialPour = (...args) => {
        placements = [];
        const result = rawTrial(...args);
        trials.push({shape:args[0].shape,placements,result});
        return result;
      };` : ''}
    return {parts:DEFAULT_PARTS,bins:DEFAULT_BINS,geometry,cylinderPour,trials,
      run(part,bin,h,dist='flat',ref=null){
        Object.assign(state,{part,bin,fillH:h,dist});
        sample=ref;
        return computeResult();
      }};
  })()`);
}

const {parts,bins,geometry,cylinderPour,run} = engine();
const [ring,box,bolt,nut] = parts, [bin,rect,small,large] = bins;
const close = (x,y,tol=1e-10) => assert(Math.abs(x-y) <= tol*Math.max(1,Math.abs(y)), `${x} != ${y}`);

// Published loose-packing fractions. Check both the interpolation and its use
// by the estimator before the container-specific wall adjustment.
for (const [aspect,phi] of [
  [.0094,.270],[.0119,.285],[.0172,.307],[.0225,.361],[.0579,.418],
  [.1229,.553],[.1656,.563],[1,.590],[4,.534],[5.6,.481],[8,.463],
  [11.2,.428],[16,.310],[22.4,.269],[32,.171],[44.8,.101],[64,.063]
]) close(cylinderPour(aspect),phi);
close(cylinderPour(2),(.590+.534)/2);
close(cylinderPour(.001),.270);
close(cylinderPour(100),.063);
for (const [aspect,phi] of [[1,.590],[4,.534],[8,.463],[32,.171]]) {
  const {model} = run({...ring,d1:4,d2:0,d3:4*aspect},large,160);
  close(model.reference,phi);
  close(model.bulk,phi);
  close(model.gain,1);
  if (aspect===32) assert.equal(model.resolved,false);
}
const cube = {...box,d1:20,d2:20,d3:20};
const compact = run(cube,bin,70), rod = run({...box,d1:10,d2:10,d3:80},bin,70);
close(compact.model.reference,.57);
close(compact.model.bulk,.57);
close(compact.model.volume,rod.model.volume);
assert(compact.ratio>rod.ratio && compact.estCount>rod.estCount);

// Geometric volume is in mm³. A through-hole removes material, whereas the
// bolt's stepped hex head and circular shaft occupy two disjoint sections.
const frame = {...box,d4:1.3};
close(geometry(ring).solid,Math.PI*(35**2-19**2)*18.5/4);
close(geometry(frame).solid,(25*20-22.4*17.4)*15);
close(geometry(nut).solid,(Math.sqrt(3)*17**2/2-Math.PI*10**2/4)*8);
close(geometry(bolt).volume,Math.sqrt(3)*13**2*5.5/2+Math.PI*8**2*40/4);

// A bolt and its reference cylinder must each generate three distinct beds
// of 240 settled parts, then reproduce the entire history on a cold rerun.
function tracedBolt() {
  const {run,trials} = engine(true);
  const q = run(bolt,bin,70);
  assert.deepEqual(trials.map(t=>t.shape),['bolt','cylinder']);
  for (const {placements,result} of trials) {
    assert.deepEqual(placements.map(row=>row.length),[240,240,240]);
    assert.equal(result.drops,720);
    assert(result.density>0 && Number.isFinite(result.density));
    assert(result.wallLoss>=0 && result.wallLoss<1);
    assert.equal(new Set(placements.map(row=>JSON.stringify(row))).size,3);
    for (const row of placements) row.forEach(([k,pos,z],i)=>{
      assert.equal(k,i);
      assert(Number.isSafeInteger(pos) && pos>=0 && Number.isFinite(z));
    });
  }
  assert(q.model.resolved && q.model.drops===720);
  close(q.model.gain,trials[0].result.density/trials[1].result.density);
  assert.notEqual(q.model.gain,1);
  close(q.model.bulk,q.model.reference*q.model.gain);
  run({...bolt,color:'#123456'},large,95,'mound');
  assert.equal(trials.length,2,'height, bin and color must not trigger another pour');
  return {trials,q};
}
assert.deepEqual(tracedBolt(),tracedBolt());

let total=0;
function monotone(p,b) {
  const previous = {flat:0,mound:0,tilt:0};
  for (let j=0;j<=25;j++) {
    const h = b.H*(j/25), flat = run(p,b,h);
    for (const dist of Object.keys(previous)) {
      const q = dist==='flat'?flat:run(p,b,h,dist);
      assert(q.ratio>0 && q.ratio<=.90 && Number.isFinite(q.ratio));
      assert(Number.isSafeInteger(q.estCount) && q.estCount>=previous[dist]);
      assert(q.estCount<=flat.estCount && q.fullCount===flat.fullCount);
      assert.equal(q.estCount,Math.round(q.vFill*1000*q.ratio/q.model.solid));
      if (!j) assert.equal(q.estCount,0);
      previous[dist]=q.estCount;
    }
    if (j===25) assert.equal(flat.estCount,flat.fullCount);
    total++;
  }
}
for (const p of [...parts,{...ring,d2:0},frame]) for (const b of bins) {
  for (const scale of [.3,1,1.5]) {
    const bigger={...p}, scaledBin={...b};
    for (const k of ['d1','d2','d3','d4']) bigger[k]*=scale;
    for (const k of ['wb','wt','lb','lt','H']) scaledBin[k]*=scale;
    const a=run(p,b,65), c=run(bigger,scaledBin,65*scale);
    close(a.ratio,c.ratio);
    close(a.model.gain,c.model.gain);
    close(a.model.wallLoss,c.model.wallLoss);
    close(a.vFill*scale**3,c.vFill);
    assert.equal(a.estCount,c.estCount);
    assert.equal(a.fullCount,c.fullCount);
    monotone(bigger,b);
  }
}
for (const p of [...parts,frame]) for (const k of ['d1','d2','d3','d4']) {
  if (p[k]) assert.notEqual(run(p,bin,60).ratio,run({...p,[k]:p[k]*1.16},bin,60).ratio,p.shape+' '+k);
}
assert(run(bolt,large,60).ratio>run(bolt,small,60).ratio);
const base=run(bolt,bin,70);
assert.equal(run(bolt,bin,70,'flat',{density:137/base.vFill}).estCount,137);

// Extending the unused top of an otherwise identical tapered bin cannot alter
// the volume or near-wall effect at the measured level.
const tapered=H=>({wb:120,lb:200,wt:120+H/2,lt:200+H/2,H,isTapered:true});
for (const dist of ['flat','mound','tilt']) {
  const short=run(nut,tapered(100),60,dist), tall=run(nut,tapered(400),60,dist);
  if (dist==='flat') close(short.vFill,1746);
  close(short.vFill,tall.vFill);
  close(short.ratio,tall.ratio);
  assert.equal(short.estCount,tall.estCount);
}
const level=rect.wb*rect.lb*65/1000;
close(run(nut,rect,65,'mound').vFill,level*(1-.22*2/3));
close(run(nut,rect,65,'tilt').vFill,level*.80);
assert.equal(total,1872);
console.log('PASS',total,'height/shape/bin cases plus units, calibration, equal-volume shapes and wall effects, reference data and deterministic 3 x 240 pours');
