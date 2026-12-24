// Shared by create and localize. Prefer exact weights, then a reported substitute.
const teamFonts={
 zh:["Noto Sans SC","PingFang SC","Microsoft YaHei"],
 ja:["Noto Sans JP","Noto Sans CJK JP","Yu Gothic"],
 ko:["Noto Sans KR","Noto Sans CJK KR","Malgun Gothic"],
 en:["Inter","Noto Sans","Arial"],
 ru:["Inter","Noto Sans","Arial"],
 hi:["Noto Sans Devanagari","Nirmala UI"],
 ur:["Noto Sans Arabic","Noto Nastaliq Urdu"],
 vi:["Inter","Noto Sans","Arial"],
 th:["Noto Sans Thai","Tahoma"],
 ar:["Noto Sans Arabic","Arial"]
};
function fontPolicy(text,locale){
 const code=(locale||"").toLowerCase().split("-")[0];
 const aliases={cn:"zh",jp:"ja",kr:"ko",vn:"vi",id:"en",fil:"en",tl:"en",it:"en",pt:"en",fr:"en",es:"en",de:"en"};
 let lang=aliases[code]||code;
 // Latin words, punctuation and numbers may accompany a local script.
 if(/[\uac00-\ud7af\u1100-\u11ff\u3130-\u318f]/.test(text))lang="ko";
 else if(/[\u3040-\u30ff]/.test(text))lang="ja";
 else if(/[\u3400-\u9fff]/.test(text)&&lang!=="ja"&&lang!=="ko")lang="zh";
 else if(/[\u0e00-\u0e7f]/.test(text))lang="th";
 else if(/[\u0900-\u097f]/.test(text))lang="hi";
 else if(/[\u0600-\u06ff]/.test(text))lang=(lang==="ur"||/[ٹڈڑںے]/.test(text))?"ur":"ar";
 else if(/[\u0400-\u04ff]/.test(text))lang="ru";
 else if(!lang)lang=/[ĂăĐđƠơƯư\u1ea0-\u1ef9]/.test(text)?"vi":"en";
 const families=teamFonts[lang];
 return families?{preferred:families[0],families}:null;
}
async function teamResolver(){
 const index=new Map(),cache=new Map();
 const norm=s=>s.toLowerCase().replace(/[\s_-]/g,"");
 for(const {fontName:f} of await figma.listAvailableFontsAsync())
  index.set(norm(f.family)+"/"+norm(f.style),f);
 return async function(text,locale,style){
  const policy=fontPolicy(text,locale);
  if(!policy)return null;
  const key=JSON.stringify([policy,style]);
  if(cache.has(key))return cache.get(key);
  const styles=[style];
  if(norm(style)==="regular")styles.push("Normal","Book");
  if(/bold|heavy|black/i.test(style))styles.push("Bold","SemiBold","Medium");
  if(/italic/i.test(style))styles.push("Italic");
  styles.push("Regular");
  for(const weight of new Set(styles)){
   for(const family of policy.families){
    const font=index.get(norm(family)+"/"+norm(weight));
    if(!font)continue;
    try{await figma.loadFontAsync(font)}catch(ignore){continue}
    const match={font,fallback:norm(font.family)!==norm(policy.preferred)||norm(font.style)!==norm(style)};
    cache.set(key,match);
    return match;
   }
  }
  cache.set(key,null);
  return null;
 };
}
async function fontChoices(input,before){
 const choices=new Map();
 if(!input.adaptFonts)return choices;
 const resolve=await teamResolver();
 for(const {locale} of input.variants){
  for(const {row,styled,font} of before){
   const text=row.translations[locale];
   if(styled||row.text===text||!fontPolicy(text,locale))continue;
   choices.set(locale+"/"+row.id,await resolve(text,locale,font.style));
  }
 }
 return choices;
}
