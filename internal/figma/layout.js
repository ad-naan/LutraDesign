// Visual triage only. Bounding boxes cannot detect missing glyphs or clipped text inside a fixed box.
function checkLayout(nodes, copy) {
  const warnings=[];
  for (const n of nodes) {
    if (n.visible===false) continue;
    const b=n.absoluteBoundingBox;
    if (!b) { warnings.push({id:n.id,reason:"no_bounds"}); continue; }
    for(let p=n.parent; p && p.type!=="PAGE"; p=p.parent) {
      const area=p.absoluteBoundingBox;
      if (area && (b.x<area.x-1 || b.y<area.y-1 ||
          b.x+b.width>area.x+area.width+1 || b.y+b.height>area.y+area.height+1)) {
        warnings.push({id:n.id,parentId:p.id,reason:p.clipsContent?"clip_risk":"outside_parent"});
        break;
      }
      if (p.id===copy.id) break;
    }
  }
  return warnings;
}
