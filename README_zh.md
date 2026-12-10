![Coverage](https://img.shields.io/badge/coverage-71.3%25-green)

目录
=================


* [简介](#简介)
* [免责声明](#免责声明)
* [其他选择](#其他选择)
* [前置要求](#前置要求)
* [功能特性](#功能特性)
* [安装](#安装)
   * [Android](#android)
* [使用方法](#使用方法)
   * [帮助](#帮助)
   * [使用示例](#使用示例)
      * [作为HTTP服务器运行](#作为http服务器运行)
      * [单次查询](#单次查询)
      * [从远程服务器进行单次查询](#从远程服务器进行单次查询)
      * [交互式查询](#交互式查询)
      * [与Neovim集成](#与neovim集成)
      * [与MacOS的hammerspoon集成](#与macos的hammerspoon集成)
      * [与FZF集成（实验性功能，仅支持MacOS）](#与fzf集成实验性功能仅支持macos)
* [如何在Neovim中使用](#neovim)
* [配置](#配置)
* [待办事项](#待办事项)
* [许可证](#许可证)
* [目录](#目录)

<!-- 由 https://github.com/ekalinin/github-markdown-toc 创建 -->
-----

# 简介
这是另一个简单的词典应用。支持多种数据源，包括朗文在线词典和用户加载的MDX/MDD词典文件。

[视频介绍（简中）](https://www.bilibili.com/video/BV1PuB5YmEeq)

# 免责声明
本应用旨在作为一个**词典**工具，可在您学习英语或撰写英文文章时使用。

它**不是**翻译器，对于翻译需求，现代基于LLM模型的工具更为合适。

推荐使用Web模式，因为在线引擎和MDX引擎都基于HTML/CSS。如果需要将输出渲染为markdown格式，则需要为每个数据源单独编写解析器和渲染器，这工作量很大且几乎不可能完成。

我只为[朗文当代英语词典](https://github.com/ChaosNyaruko/ondict/releases/download/v0.0.5/Longman.Dictionary.of.Contemporary.English.mdx)编写了一个简单的markdown渲染器，您可以在某些发布版本中下载到，这样您就可以在某些情况下（比如在没有"web核心"的TUI编辑器插件中，或者直接在终端中）粗略地使用其markdown渲染输出。

# 其他选择
- [ninja33的出色作品](https://github.com/ninja33/mdx-server)
- [Golden](http://www.goldendict.org/)
- [欧路词典](https://www.eudic.net/v4/en/app/eudic)
- [深蓝词典](https://www.ssdlsoft.com)
- ...

市面上有一些类似的产品。它们都是成熟的产品，但可能不太适合我（或您）的某些使用场景。相比之下，这个应用虽然还不够完善，但也有其独特的优势：
- 可以作为CLI应用程序使用，符合UNIX标准输出约定。因此您可以进一步处理输出，或将其嵌入到任何类UNIX的CLI工具中，然后轻松地集成到您的CLI/TUI工作流程中。
- 输出可以是纯文本（如Markdown格式），因此您可以使用任何渲染器来渲染它。您还可以将其嵌入到您的可扩展编辑器中。我们提供了开箱即用的[neovim](https://neovim.io)集成。
- 原始输出（特别是MDX词典）就是HTML/CSS/JavaScript，所以您可以直接用它搭建服务器，通过浏览器随时随地访问，无需安装任何其他应用。例如：[演示网站](https://ondict.freecloud.dev)
- 易于跨平台。核心使用Go语言编写。
- 免费开源，如果您喜欢就fork/PR/issue吧！

# 前置要求
- Go版本 >=1.16，并将$GOBIN添加到您的$PATH中
- Neovim版本 >= 0.9.1（推荐，因为我是在这个版本上开发的，但之前的版本也可能可以使用，只需要一些"lsp"工具（不是lsp功能本身）。理论上也可以稍作修改移植到Vim上，但我目前还不太熟悉vim的popup功能）

# 功能特性
- 可以Web模式部署在私有服务器上，没有任何遥测
- 基于[朗文在线词典](https://ldoceonline.com)的**在线**查询支持
- 与(n)vim集成，随意在您使用的任何编辑器中使用！
- 在离线模式下，支持MDX引擎。在线引擎可能更全面和更新，但由于首次需要进行HTTP请求，所以速度较慢。而离线模式可以在没有网络连接的情况下工作，但需要预先加载[词典文件](#离线)。
  惰性加载支持跨多个压缩记录块的 MDX 词条和 MDD 资源，按完整字节区间读取内容。
  MDX/MDD 的常用约定（`@@@LINK=`、`entry://`、`sound://`、文件头属性等）以及 ondict 尚未支持的部分，见 [`docs/mdx-conventions_zh.md`](docs/mdx-conventions_zh.md)。
- 当 `vocab.db` 已构建时，还可以用 SQLite FTS 在释义内容里反向搜索关键词。
- **Android 应用** — 原生 APK，在手机上直接运行完整的词典服务。可直接在手机上导入 MDX 文件，应用会自动构建 SQLite 缓存，后续启动极快。

`vocab.db` 是派生缓存，不能替代源 MDX 文件。启动时会校验词典配置及顺序、类型、
分词器和 MDX 内容哈希；输入变化或旧缓存缺少身份元数据时会重新构建，成功后才替换缓存。
SHA-256 校验会在启动时顺序读取一次各个启用的 MDX 文件。修改在重启进程后生效，
不提供热重载；重建完成前释义反向搜索不可用。

# 安装
## 从源码构建（推荐）
```console
go install github.com/ChaosNyaruko/ondict@latest
```
或
```console
git clone https://github.com/ChaosNyaruko/ondict.git
make install
```
## 初始化
安装完成后，您可以运行初始化命令来自动设置配置并下载默认词典。
```console
ondict -init
```
它将引导您完成以下步骤：
1. 创建配置目录和文件。
2. 下载默认的朗文当代英语词典（MDX）。
3. 下载发音/图片数据（MDD）。
4. 将词典转换为SQLite格式，以加快启动速度并启用释义搜索（可选但推荐）。

## <a name="android"></a>Android

从 [Releases 页面](https://github.com/ChaosNyaruko/ondict/releases/latest) 下载最新 APK，安装到手机即可。

> **要求**：Android 11+（目标 API 36）。若从应用商店外安装，需在手机设置中开启"允许安装未知来源应用"。

### 工作原理

Android 应用通过 [gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile) 内嵌 Go 词典引擎。原生控件直接调用 Go 查询和补全，WebView 负责渲染词条。启动时先初始化路径和本地数据库，词典加载则等配置完成后再进行。

### 词典配置

1. 打开应用，点击 **Import Dict**（或菜单按钮）
2. 从本地存储选择 `.mdx` 文件
3. 设置词典类型（如 `LONGMAN/Easy`、`MDX` 等）
4. 点击 **Done** 返回查词页。全新安装后首次导入词典，无需重启应用即可查询；应用会在后台构建 SQLite 缓存，供后续启动使用。

词典仍按进程加载一次；已有词典加载完成后再修改词典列表，目前不支持热重载。

### 数据存储

所有用户数据（导入的词典、生词本、查询历史）均存储在应用私有目录中，**更新 APK 不会丢失数据**，只有卸载应用才会清除数据。

## 使用Docker并在容器中作为HTTP服务器运行
为了方便起见，推荐将容器中的配置目录被重新映射/挂载到您的主机配置目录，所有生成的内容（如查询历史）都会被转储到这个目录中。不会产生除此以外其他对主机文件系统的污染。
### 本地
```console
docker build . -t ondict
docker run --rm --name ondict-app --publish 1345:1345 --mount type=bind,source={your $HOME/.config/ondict},target=/root/.config/ondict  ondict
```
### 远程
```console
docker run --rm --name ondict-app --publish 1345:1345 --mount type=bind,source={your $HOME/.config/ondict},target=/root/.config/ondict  chaosnyaruko/ondict:latest
```

# 可单独使用的解析工具
```console
go install github.com/ChaosNyaruko/ondict/cmd/dumpdict@latest
```
如果你并不需要一个完整的server或词典工具，只是想解析一下MDX文件拿到里面的内容，你可以使用上述命令安装一个dumpdict工具。

这个工具主要功能是解析MDX文件，并把它们记录到一个sqlite3数据库的文件中。它也可以解析MDD文件，并把其中的发音、图片等静态资源导出到Ondict的缓存目录。

也可以指定释义搜索索引的 tokenizer：
```console
dumpdict -f path/to/dict.mdx -fts-tokenizer trigram
```
如果想提前导出MDD资源供Web服务使用：
```console
dumpdict -f path/to/dict.mdd
```
当传入MDX文件时，如果旁边存在同名的`.mdd`文件，`dumpdict`也会自动导出它。目录模式会同时扫描`.mdx`和`.mdd`文件。

MDD资源只能导出到缓存目录内。通过路径或符号链接越出该目录时会返回错误；报错前已导出的资源不会回滚。

可以参考[这个文件](./schema.sql)中的vocab表结构进行查看，或二次开发！

# 使用方法
## 帮助
```console
ondict 
```
```console
ondict -h
```

## 使用示例
### 作为HTTP服务器运行
又称Web模式，**推荐使用**。

本应用可以作为HTTP服务器运行，支持远程获取和查询，具有缓存和加速功能。
```console
ondict -serve -listen=localhost:1345 -e=mdx
```
发起HTTP请求
```console
curl "http://localhost:1345/?query=apple&engine=mdx&format=x"
```
或者直接打开浏览器，访问localhost:1345即可！

如果您使用网页浏览器访问URL，建议将format设置为"html"。浏览器将自动渲染出比"CLI"界面更美观的页面。

现在 HTML 首页支持两种模式：
- Headword：直接进入词条页
- Definition：查询 SQLite FTS 索引并浏览结果卡片

HTML server 还提供独立的 Word Bank 页面：`/words`。
你可以在词条页或释义搜索结果卡片上保存想学习的新词，然后到 `/words` 里复习、重新打开词条或移除单词。
Word Bank 独立于普通查询历史，数据保存在 Ondict 配置目录下的 `wordbank.db` 中。

`/auth`历史复习接口要求先通过`/login`登录；未登录请求只会重定向，不返回历史记录。这不是全站认证。当前内置登录凭据和Cookie签名密钥仍固定在源码中，因此请限制服务器的网络访问范围，或在对外开放前通过反向代理实施独立认证。

### 数据库合并（离线）

如果你在多台设备上累积了不同的 `wordbank.db` / `history.db`（比如笔记本+台式机，或换手机前后），`ondict merge` 子命令可以将它们合并到一份，使用 `update_time` 做最后写入者获胜（last-writer-wins），并通过逐行的墓碑（tombstone）让删除也能传播：

```sh
ondict merge wordbank --dst merged.db src1.db src2.db src3.db
ondict merge history  --dst merged.db src1.db src2.db [--dry-run]
```

选项可以放在源文件路径之前、之间或之后。`--dry-run`只预览合并，不应用行数据变更；`--dry-run=false`会执行合并。对于以`-`开头的源文件路径，请在它们之前使用`--`终止选项解析。

dry-run仍会打开数据库，并可能执行建库或schema迁移，因此不是严格只读操作。

对于 history，合并后的 `count` 取各来源的 `MAX`（幂等：重复合并同一个源不会出现重复计数）。

Wordbank合并遵循SQLite的`NOCASE`规则：`Apple`和`apple`等ASCII大小写变体视为同一个词，非ASCII大小写变体仍分别保留。已有记录保留目标库的原始拼写；history中的单词身份仍区分大小写。

每个来源到目标库的合并都在一个SQLite写事务内完成，包括冲突判定，避免并发同步或本地写入使合并快照过期。失败时会回滚该来源的整批写入；不同源文件以及wordbank/history两个数据库之间仍是独立事务。

完整的设计依据见 [`docs/adr/0001-wordbank-history-sync.md`](docs/adr/0001-wordbank-history-sync.md)。

### 云端同步（自托管）

可以让一台常驻的 ondict 实例（家里的服务器、NAS、VPS）作为同步服务器，让手机、笔记本、纯网页用户最终汇聚到同一份 Word Bank 与历史。同步接口位于 `/sync/v1`，使用 HTTP Basic Auth 鉴权。

服务端（推荐用 Caddy / nginx 做 TLS 终端）：

```sh
export ONDICT_SYNC_USER=alice
export ONDICT_SYNC_PASSWORD='something-strong'
ondict -serve -listen=:1345 -sync-server -sync-data-dir=/var/lib/ondict/sync
```

桌面端客户端（一次性或常驻）：

```sh
export ONDICT_SYNC_USER=alice
export ONDICT_SYNC_PASSWORD='something-strong'
ondict sync --base-url https://sync.example.com                      # 一次性
ondict sync --base-url https://sync.example.com --loop 10m \
            --gc-tombstones-after 2160h                              # 常驻，每 10 分钟同步，墓碑保留 90 天
```

Android 端：在 Activity 里调用 `mobile.ConfigureSync(baseURL, user, pass)` 然后 `mobile.Sync()` 即可。原生 `mobile.QueryEntry()` 会把每次非空白查询（包括未命中）记录到共享 SQLite 历史库，查询次数和时间可同步到上游。自动补全和资源请求不记录历史；历史写入失败不影响查词。

完整的部署 / 迁移指南（含"把现有 `~/.config/ondict/{wordbank,history}.db`
转成 sync 用户库"的步骤）见
[`docs/sync-deployment.md`](docs/sync-deployment.md)。

您也可以将其部署在您的服务器上，作为Nginx的上游，或者直接用合适的ip/端口暴露它。

您可以在本地运行`make serve`来查看简单示例。由于我的前端技能有限，页面可能比较简陋，请见谅 :(。

还有很多[待办事项](./todo.md)，欢迎给我提PR，为这个尚未成熟的项目做出贡献，提前感谢。

### 单次查询
单次查询会在首次调用时需要一些时间，因为需要进行一些加载工作。
它会使用unix domain socket启动一个本地服务器。

#### 在线引擎（不需要指定-e选项）：
```console
ondict -q <word> [-e anything]
```
![Gif](./assets/e1_online.gif)

#### mdx引擎（ldoce5）：
```console
ondict -q <word> -e mdx
```
![Gif](./assets/e1_mdx.gif)

#### 释义反向搜索（需要 SQLite 词库）：
```console
ondict -q "kidney problem" -search-def -e mdx
```

### 从远程服务器进行单次查询
```console
ondict -q <word> -remote localhost:1345
```
![Gif](./assets/e1_mdx_remote.gif)

### 交互式查询
```console
ondict -i -e mdx
```
输入 `.help` 查看可用命令。
![Gif](./assets/e1_mdx_interactive.gif)

### 与Neovim集成
参见[与Neovim集成](#neovim)
![Gif](./assets/e1_mdx_nvim.gif)

### 与MacOS的hammerspoon集成
![Gif](./assets/e1_mdx_hammerspoon.gif)

##### 已知问题：
如果您使用hammerspoon的"task"功能（即"hs.task.new"然后"xx::start"），某些词的查询会阻塞进程，无法看到结果（因为还没有返回），比如"test"。但在真正的web模式下没有这样的问题，这种情况只在hammerspoon中出现。

目前还不知道原因，同样的词查询在[Neovim集成](#neovim)中也能正常工作，后者也使用Lua作为其异步运行时。因此我猜测可能与实现有关，这可能是hammerspoon的一个bug。

##### 解决方案
使用hs.execute代替hs.task（注意shell转义），这是执行任务的"同步"方法。普通查询足够快，您不会注意到差异，会"立即"看到结果。参见[示例](https://github.com/ChaosNyaruko/dotfiles/blob/mini/hammerspoon/init.lua#L90)

### 自动补全与释义搜索

#### 自动补全
Web 补全接口支持两种模式：

- 前缀模式（默认）：`GET /complete?prefix=app`
- FZF 风格模糊模式：`GET /complete?prefix=apd&mode=fzf`

模糊模式在进程内实现，不再依赖外部 `fzf` 二进制。HTML 首页的搜索框在 Headword 模式下会自动调用该接口；切换到 Definition 模式时自动补全关闭。

#### 释义反向搜索页
当 `vocab.db` 已构建后，可通过以下地址访问释义搜索结果页：

```
GET /search?query=heart+attack&mode=definition&format=html
```

页面会列出匹配释义的词条卡片，每张卡片可直接跳转到词条页，也可一键保存到 Word Bank。

## 配置
`config.json` 现在可以带上释义搜索索引配置：

```json
{
  "dicts": [
    {
      "name": "Longman Dictionary of Contemporary English",
      "type": "LONGMAN/Easy"
    }
  ],
  "search": {
    "definition_index": {
      "tokenizer": "unicode61"
    }
  }
}
```

支持的 tokenizer：
- `unicode61`：默认值，更适合英文单词/短语搜索
- `trigram`：更适合子串风格匹配，也更适合部分 CJK 场景，但 3 个字符以下的查询能力有限

### 与FZF集成（实验性功能，仅支持MacOS）
```console
ondict -fzf
```
您需要安装[FZF](https://github.com/junegunn/fzf)，并且ondict服务器监听在localhost:1345（目前正在开发中）
![Gif](./assets/ondict_fzf.gif)
# <a name="neovim"></a>如何在Neovim中使用
1. 使用插件管理器或手动安装插件。
2. 使用 `:lua require("ondict").query()` 来查询光标下的单词（\<cword\>）。
3. 为自己定义一个更方便的映射来调用它。注意：在可视模式下，请使用 "\<cmd\>lua require("ondict").query()\<cr\>"。这样可以捕获"选中"的单词。否则，"模式"会被改变，只能查询光标下的单词（\<cword\>）。

## 安装
### 使用[lazy插件管理器](https://github.com/folke/lazy.nvim)，比较推荐这一种（现在应该很少neovim用户手动装插件吧）
```lua
require("lazy").setup({
  spec = {
    -- add your plugins here
    {
        "ChaosNyaruko/ondict",
        event = "VeryLazy",
        build = function(plugin)
            require("ondict").install(plugin.dir)
        end,
        dev = false,
        config = function()
            require("ondict").setup("localhost:1345") -- If you already have a running ondict server, you can just specify the address.
        end
    },
  },
  -- Configure any other settings here. See the documentation for more details.
  -- colorscheme that will be used when installing plugins.
  -- automatically check for plugin updates
  checker= { enabled = false },
})
```

### 手动安装
```console
cd ~/.local/share/nvim/site/pack/packer/start/
git clone https://github.com/ChaosNyaruko/ondict.git
cd ondict
go install .
```

## 映射示例
```vimscript
nnoremap <leader>d <cmd>lua require("ondict").query()<cr>
vnoremap <leader>d <cmd>lua require("ondict").query()<cr>
```

```lua
vim.keymap.set("n", "<leader>d", require("ondict").query)
vim.keymap.set("v", "<leader>d", require("ondict").query)
```


# <a name="离线"></a>离线词典文件
将词典文件放在$HOME/.config/ondict/dicts中，支持的格式有：
- "键值对"组织的JSON文件。
- MDX文件，参考[mdict](https://mdict.org)或[pdawiki](https://pdawiki.com/forum/)。

# 配置

## XDG_CONFIG_HOME约定
```
// cd ~/.config/ondict
.
├── config.json
├── dicts
│   ├── LDOCE5++ V 1-35.mdd
│   ├── LDOCE5++ V 1-35.mdx
│   ├── LM5style.css
│   ├── LM5style_vanilla.css
│   ├── Longman Dictionary of Contemporary English.css
│   ├── Longman Dictionary of Contemporary English.mdx
│   ├── ODE_Zh.css
│   ├── ahd3af.css
│   ├── oald9.css
│   ├── oald9.mddx
│   └── oald9.mdx
├── history.db        # SQLite 查询历史（参与同步）
├── history.table     # 易读的追加日志（仅桌面，不参与同步）
├── wordbank.db       # SQLite 生词本（参与同步）
└── sync/             # 仅同步服务器端会出现
    └── <user>/
        ├── wordbank.db
        └── history.db
```
## config.json示例
```json
{
  "dicts": [
    {
      "name": "LDOCE5++ V 1-35",
      "type": "LONGMAN5/Online"
    },
    {
      "name": "Longman Dictionary of Contemporary English",
      "type": "LONGMAN/Easy",
      "css": "Longman Dictionary of Contemporary English"
    },
    {
      "name": "oald9",
      "css": "oald9"
    }
  ]
}
```

## CSS加载

`config.json` 中的每个词典条目可以包含一个可选的 `"css"` 字段，其值为位于 `dicts/` 目录中的 CSS 文件的**名称（不含 `.css` 扩展名）**。服务器在以HTML格式渲染词典条目时，会将匹配的CSS注入 `<style>` 标签中，从而应用MDX词典的专属样式。

CSS按以下优先级进行解析：

1. **明确指定的 `"css"` 字段** – 例如 `"css": "oald9"` 会加载 `dicts/oald9.css`。
2. **已知前缀自动检测** – 名称中包含 `LDOCE5` 的词典会自动使用 `LM5style.css`，无需任何配置。
3. **全局默认值** – `config.json` 顶层的 `"default_css"` 键作为最后的兜底，例如 `"default_css": "LM5style"`。
4. **不做任何处理** – 如果无法解析到CSS，或文件不存在，则该条目不会附加任何额外样式。

包含全局默认值的示例：

```json
{
  "default_css": "LM5style",
  "dicts": [
    { "name": "LDOCE5++ V 1-35", "type": "LONGMAN5/Online" },
    { "name": "oald9", "css": "oald9" }
  ]
}
```

# 待办事项
还有很多[待办事项](./todo.md)，欢迎给我提PR，为这个尚未成熟的项目做出贡献，提前感谢。

# 许可证
[许可证](./LICENSE) 
