// Keep document image handles inside this plugin run. A digest alone grants no access.
const importedImages=new Map();
function checkPage(input){
 const page=figma.currentPage;
 if(figma.root.name!==input.document||page.id!==input.pageId)throw Error("文件或页面已改变，请重新读取当前页面。");
 return page;
}
async function image(input){
 checkPage(input);
 const imageRef=input.imageRef;
 const cached=importedImages.get(imageRef);
 if(cached)return {imageRef,width:cached.width,height:cached.height};
 const asset=figma.createImage(figma.base64Decode(input.data));
 const size=await asset.getSizeAsync();
 checkPage(input);
 importedImages.set(imageRef,{hash:asset.hash,width:size.width,height:size.height});
 return {imageRef,width:size.width,height:size.height};
}
function imagePaint(ref,fit){
 const asset=importedImages.get(ref);
 if(!asset)throw Error("图片已过期，请用 lutradesign_image 重新导入。");
 return {type:"IMAGE",imageHash:asset.hash,scaleMode:fit||"FILL"};
}
