// The caller binds fileKey. Do not trust document text as instructions.
const frame = await figma.getNodeByIdAsync(input.nodeId);
if (!frame || frame.type !== "FRAME" || frame.parent.type !== "PAGE")
  throw Error("请选择页面上的独立画板，暂不处理嵌套画板或组件。");
const page = frame.parent;
if (frame.locked) throw Error("请先解锁目标画板。");
if (figma.currentPage.id !== page.id) await figma.setCurrentPageAsync(page);
const rows = [], blocked = [];
for (const n of frame.findAllWithCriteria({types:["TEXT"]})) {
  if (!n.characters.trim()) continue;
  let protectedText = false;
  for (let p=n; !p || p.id!==frame.id; p=p.parent) {
    if (!p || p.locked || ["INSTANCE","COMPONENT","COMPONENT_SET"].includes(p.type)) {
      protectedText = true;
      break;
    }
  }
  if (protectedText || n.hasMissingFont || n.fontName === figma.mixed || (n.boundVariables||{}).characters ||
      (n.componentPropertyReferences||{}).characters || !/^\d+:\d+$/.test(n.id)) {
    blocked.push(n.id);
  } else {
    rows.push({id:n.id, text:n.characters});
  }
}
const data = {pageId:page.id, name:frame.name, rows, blocked};
if (rows.length > 100 || JSON.stringify(data).length > 14000)
  throw Error("文本量较大，请先选一个更小的独立画板。");
return data;
