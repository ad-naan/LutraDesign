// Bounding boxes and simple paint stacks are triage signals, not a rendered preview.
function layoutSolid(node) {
  const fills=node.fills;
  if (!Array.isArray(fills)) return null;
  const paints=fills.filter(p=>p.visible!==false && p.opacity!==0);
  return paints.length===1 && paints[0].type==='SOLID' ? paints[0] : null;
}

function layoutLuminance(c) {
  function linear(v) {
    return v<=0.04045 ? v/12.92 : Math.pow((v+0.055)/1.055,2.4);
  }
  return 0.2126*linear(c.r)+0.7152*linear(c.g)+0.0722*linear(c.b);
}

function checkTextStyle(n,box,parent,siblings,warnings) {
  if (n.rotation || n.isMask || !n.characters.trim()) return;
  let clear=true, found=false, overlap=false;
  for (const sibling of siblings) {
    if (sibling.id===n.id) { found=true; break; }
    if (sibling.visible===false || sibling.opacity===0) continue;
    const b=sibling.absoluteBoundingBox;
    if (!b) { clear=false; continue; }
    const dx=Math.min(box.x+box.width,b.x+b.width)-Math.max(box.x,b.x);
    const dy=Math.min(box.y+box.height,b.y+b.height)-Math.max(box.y,b.y);
    if (dx<=0 || dy<=0) continue;
    clear=false;
    // One pair per later layer; use the full sibling order even in paged audits.
    if (!overlap && sibling.type==='TEXT' && !sibling.rotation && !sibling.isMask &&
        sibling.characters.trim() && dx>2 && dy>2 && dy>0.2*Math.min(box.height,b.height)) {
      warnings.push({id:n.id,otherId:sibling.id,reason:'text_overlap_risk'});
      overlap=true;
    }
  }
  if (!found || !clear || typeof n.fontSize!=='number' || parent.itemReverseZIndex) return;
  const bg=layoutSolid(parent), fg=layoutSolid(n);
  if (!bg || !fg || bg.opacity<1 || parent.opacity<1) return;
  const alpha=(fg.opacity===undefined?1:fg.opacity)*(n.opacity===undefined?1:n.opacity);
  const color={};
  for (const k of ['r','g','b']) color[k]=fg.color[k]*alpha+bg.color[k]*(1-alpha);
  const a=layoutLuminance(color), b=layoutLuminance(bg.color);
  const ratio=(Math.max(a,b)+0.05)/(Math.min(a,b)+0.05);
  const bold=n.fontName && /bold|black|heavy/i.test(n.fontName.style || '');
  const minimum=n.fontSize>=24 || (bold && n.fontSize>=18.67) ? 3 : 4.5;
  if (ratio<minimum) warnings.push({id:n.id,reason:'low_contrast',ratio:Number(ratio.toFixed(2)),minimum});
}

function checkLayout(nodes, copy) {
  const warnings=[], groups=new Map();
  for (const n of nodes) {
    if (n.removed || n.visible===false || n.opacity===0) continue;
    const b=n.absoluteBoundingBox;
    let hidden=false, outside=null;
    for(let p=n.parent; p && p.type!=="PAGE"; p=p.parent) {
      if (p.visible===false || p.opacity===0) { hidden=true; break; }
      const area=p.absoluteBoundingBox;
      if (!outside && b && area && (b.x<area.x-1 || b.y<area.y-1 ||
          b.x+b.width>area.x+area.width+1 || b.y+b.height>area.y+area.height+1)) {
        outside={id:n.id,parentId:p.id,reason:p.clipsContent?"clip_risk":"outside_parent"};
      }
      if (p.id===copy.id) break;
    }
    if (hidden) continue;
    if (!b) { warnings.push({id:n.id,reason:"no_bounds"}); continue; }
    if (outside) warnings.push(outside);
    const parent=n.parent;
    if (n.type!=='TEXT' || !parent || parent.type==='PAGE') continue;
    if (!groups.has(parent.id)) groups.set(parent.id,parent.children || []);
    const siblings=groups.get(parent.id);
    // Bound pair comparisons on large imported documents.
    if (siblings.length<=256) checkTextStyle(n,b,parent,siblings,warnings);
  }
  return warnings;
}
