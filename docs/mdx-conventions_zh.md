# MDX/MDD 常用约定与 ondict 支持情况

[English](mdx-conventions.md)

MDX/MDD 没有正式规范。下面是 MDict、GoldenDict 和词典制作者普遍遵循的约定，每一项都注明了 ondict 目前是否支持、在哪里实现。

图例：✅ 支持 · ⚠️ 部分支持 · ❌ 不支持

## 词条内容里的约定

| 约定 | 含义 | ondict |
|---|---|---|
| `@@@LINK=target` | 整条记录是一个跳转，指向另一个词条。常用于变形词（`went` → `go`）、异体拼写、缩写。LDOCE5++ 还用它把单词指向插图词条，比如 `apple` → `ldoce4188jpg`。 | ⚠️ 显示成 "See *target* for more" 链接（`util.ReplaceLINK`），不会自动跳过去。如果目标是图片词条（见下文），直接显示图片。 |
| `entry://word` | 链接到另一个词条。 | ✅ 改写成 `/dict?query=...`（`render.EntryHandler`）。 |
| `entry://word#anchor` | 链接到另一个词条里的某个锚点。 | ✅ 保留锚点，去掉末尾的 `__a`。 |
| `entry://#anchor` | 在当前词条内部跳转。 | ❌ 没有特殊处理，会变成查询一个空词。目前用到的词典里都没有出现。 |
| `sound://path.mp3` | 播放 MDD 里的音频。 | ✅ 改成 `data-audio-src`，点击就地播放（`render.SoundHandler`）。 |
| `bword://word` | 较老的词条链接写法，源自 Babylon / StarDict。 | ❌ |
| 相对路径资源：`src="x.png"`、`href="x.css"`、`<script src="x.js">` | 从词典的 MDD 里读取。 | ⚠️ 图片、音频、CSS 从 MDD 提供（`render.ImgHandler`、`MddFileHandler`）。词典自带的脚本可能会被加载，但 ondict 不依赖它们，需要的功能自己实现（例如 LDOCE 插图由 `ShowImageHandler` + `dict.html` 完成）。 |

## 文件层面的约定

| 约定 | 含义 | ondict |
|---|---|---|
| 记录结尾 | UTF-8 词条通常以 `\r\n\0` 结尾。 | ✅ `ReplaceLINK` 依赖末尾的 `\0` 判断。 |
| MDD 资源的键 | 以反斜杠开头，路径也用反斜杠，比如 `\media\english\breProns\doctor.mp3`。 | ✅ `MDict.GetFile` 反斜杠形式和原始名字都会试。 |
| 资源名不区分大小写 | MDict 运行在 Windows 上，文件系统不区分大小写，所以词典 HTML 里可能写 `Snd_UK.png`，MDD 里的键却是 `\snd_uk.png`。GoldenDict 等阅读器查资源时会忽略大小写。 | ❌ 资源查找区分大小写。目前用到的词典没有遇到问题。 |
| 图片词条 | 有的词典把插图存成 MDX 词条而不是 MDD 文件：键名把扩展名直接拼在后面（LDOCE5++ 的 `ldoce4188jpg`），内容是一个隐藏的 `<span base64="data:image/jpeg;base64,...">`。 | ✅ MDD 里找不到 `/ldoce4188.jpg` 时，会解码这个词条来提供图片（`sources.imageEntryFile`）；指向这类词条的 `@@@LINK` 显示成缩略图，点击后放大查看。 |
| 分卷 MDD | 资源太大时拆成 `name.mdd`、`name.1.mdd`、`name.2.mdd`…… | ❌ 只读 `name.mdd`。 |
| 同名 CSS、JS | `name.mdx` 旁边的 `name.css`、`name.js` 是这本词典的样式和脚本。 | ⚠️ dicts 目录下所有 `.css` 都会被加载并拼在一起（`sources.loadAllCss`）；同名 JS 不加载。 |

## 文件头（Header）属性

| 属性 | 含义 | ondict |
|---|---|---|
| `GeneratedByEngineVersion` | 文件格式版本，`1.2` 或 `2.0`。 | ⚠️ 只支持 `2.0`，其他版本直接中止解析。 |
| `Encoding` | 文本编码：UTF-8、UTF-16、GBK/GB18030、Big5。MDD 的键固定是 UTF-16。 | ⚠️ 只支持 UTF-8 和 UTF-16，GBK/Big5 内容不做转码，原样输出。 |
| `Encrypted` | 按位标记。`2`：词条索引加密，不需要密钥就能解。`1`：记录头用用户注册码加密。 | ⚠️ 支持 `2`；`1`（需要注册码）不支持。 |
| `Format` | `Html` 或 `Text`。 | ⚠️ 一律按 HTML 处理。 |
| `StyleSheet`（配合 `Compact`/`Compat`） | Text 格式的词典在正文里写 `` `1` `` 这样的标记，StyleSheet 把每个数字对应到一对开始/结束 HTML 标签。 | ❌ 只解析了字段，没有做替换。 |
| `KeyCaseSensitive` | 查词是否区分大小写。 | ⚠️ 解析了但不使用；查词一律不区分大小写（IExact / SQLite `NOCASE`）。 |
| `StripKey` | 查词前是否去掉键里的标点和空格。 | ❌ |

## 备注

- 目前常用的词典（LDOCE5++、Longman Easy、OALD9）都是 HTML 格式、UTF-8、引擎 2.0，只用到了上面已支持的约定。不支持的部分主要在换用其他词典时才会遇到。
- LDOCE5++ 有 184 个图片词条，另有 818 条 `@@@LINK` 把单词指向它们（比如 `apple` → `ldoce4188jpg`，即 fruit 那张水果图）。
