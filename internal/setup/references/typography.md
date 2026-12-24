# 多语言字体指南

不安装或分发字体。先通过 lutradesign_library 确认字体和字重。优先遵循用户指定的 family 和已有品牌规范；无指定时，拉丁与西里尔文字优先 Inter，中文、日文、韩文、泰文、天城文和阿拉伯文字优先对应的 Noto Sans 字体。中文繁体可指定 Noto Sans TC。多语混排可拆分为独立图层或 runs。

翻译默认只适配副本中符合条件的文字。需要保留原字体时传 adaptFonts=false。检查 fontFallbacks，用 lutradesign_audit 回读实际字体，再用 lutradesign_preview 核对缺字、截断和换行。缺字时请用户选择可用的授权字体。
