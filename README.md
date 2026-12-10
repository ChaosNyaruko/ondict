[简体中文](./README_zh.md)
![Coverage](https://img.shields.io/badge/coverage-71.3%25-green)

Table of Contents
=================

* [Introduction](#introduction)
* [Disclaimer](#disclaimer)
* [Other choices](#other-choices)
* [Prerequisites](#prerequisites)
* [Features](#features)
* [Installation](#installation)
   * [Android](#android)
* [Usage](#usage)
   * [Help](#help)
   * [Examples](#examples)
      * [Work as an HTTP server](#work-as-an-http-server)
      * [One-shot query](#one-shot-query)
      * [One-shot query, but from remote server](#one-shot-query-but-from-remote-server)
      * [A "repl" querier](#a-repl-querier)
      * [Work with Neovim](#work-with-neovim)
      * [For MacOS, work with hammerspoon](#work-with-hammerspoon)
      * [Integrated with FZF (experimental and MacOS only)](#integrated-with-fzf-experimental-and-macos-only)
* [How to use it in Neovim](#neovim)
* [Configuration](#configuration)
* [TODOs](#todos)
* [LICENSE](#license)
* [Table of Contents](#table-of-contents)

<!-- Created by https://github.com/ekalinin/github-markdown-toc -->
-----

# Introduction
Yet another simple dictionary application. Support multiple sources, including Longman online dictionary, and user-loaded MDX/MDD dictionary files.

[视频介绍（简中）](https://www.bilibili.com/video/BV1PuB5YmEeq)

# Disclaimer
It is trying to be just a **dictionary**, which you may need during your English study or writing some English posts. 

It is _NOT_ a "translator", in which scenario an LLM model based tool is more suitable in modern days.

Web mode is RECOMMENDED, because both the online engine and MDX engine are based on HTML/CSS stuff. So when you need its output to be rendered as markdown, a independent parser and renderer need to written for each source, that's quite a lot of work and almost impossible.

I just write a simple markdown renderer for [Longman Dictionary of Contemporary English](https://github.com/ChaosNyaruko/ondict/releases/download/v0.0.5/Longman.Dictionary.of.Contemporary.English.mdx) MDX dictionary, which I uploaded in some releases, so that you can roughly use its markdown rendered output in some cases, such as working as a TUI(which has no "web core") editor plugin, or just using it in the terminal.

# Other choices
- [ninja33's wonderful work](https://github.com/ninja33/mdx-server)
- [Golden](http://www.goldendict.org/)
- [Eudic](https://www.eudic.net/v4/en/app/eudic)
- [深蓝](https://www.ssdlsoft.com)
- ...

There are some similar products. They are all mature products, but may not suit me(or you) in some cases. Compared to these, this application is not yet so well polished, but it has its own advantages.
- It can serve as a CLI application, conforming to the UNIX stdout convention. So you can further process the output, or embed it into any UNIX-like CLI tools, then integrate it into your CLI/TUI based workflow very easily.
- The output can be plain text(such as Markdown format), so feel free to render it with any renderer. You can also embed it into your extensible editor. I provide [neovim](https://neovim.io) integration out of the box.
- The raw output(for MDX dictionaries especially) are just HTML/CSS/JavaScript, so your can just use it to build a server, which you can access anywhere by your browser, without having to install any other apps. E.g. [Demo Website](https://ondict.freecloud.dev)
- Easy to cross platform. The core is written in Go. 
- It's free and open source, just fork/PR/issue it if you like!

# Prerequisites
- Go version >=1.16, and add $GOBIN in your $PATH
- Neovim version >= 0.9.1 (recommended, because I developed it on this version, but previous versions may also use it, only some "lsp" utils (not lsp feature itself) are required. So it can also be ported to Vim with little effort theoretically, but I am not quite familiar with vim's popup feature yet)

# Features
- You can deploy it on your own server in Web/HTTP mode, no telemetry.
- **Online** query support based on [Longman online dictionary](https://ldoceonline.com)
- Integrated with (n)vim, feel free to use it in whatever editor you are using!
- In the offline mode(do not need extra online queries itself), MDX engine is supported. The online engine may be more comprehensive and updated, but they are slow since an HTTP request is made for the first time. The offline mode, however, can work without internet connection, but pre-loaded [dictionary files](#offline) are needed.
  Lazy loading reads complete MDX entries and MDD resources even when they span multiple compressed record blocks.
  See [`docs/mdx-conventions.md`](docs/mdx-conventions.md) for the MDX/MDD conventions (`@@@LINK=`, `entry://`, `sound://`, header attributes, …) and which ones ondict does not support yet.
- When `vocab.db` is built, offline definitions can also be searched by keyword through SQLite FTS.
- **Android app** — a native APK that runs the full dictionary server on-device. Import your MDX files directly on the phone; the app auto-builds a SQLite cache so subsequent launches are fast.

`vocab.db` is a derived cache, not a replacement for the source MDX files. At startup,
Ondict verifies the configured dictionary order/types, tokenizer and MDX content hashes.
Changed inputs or legacy caches without identity metadata trigger a rebuild; only a
complete build replaces the cache. SHA-256 verification adds one sequential read of
each enabled MDX at startup. Changes take effect after restarting the process, not
through hot reload; definition search is unavailable until rebuilding finishes.

# Installation
## Build from source(Recommended)
```console
go install github.com/ChaosNyaruko/ondict@latest
```
or 
```console
git clone https://github.com/ChaosNyaruko/ondict.git
make install
```

## Initialization
After installation, you can run the initialization command to set up the configuration and download the default dictionary automatically.
```console
ondict -init
```
It will guide you through:
1. Creating the configuration directory and file.
2. Downloading the default Longman Dictionary (MDX).
3. Downloading the pronunciation/image data (MDD).
4. Converting the dictionary to SQLite format for faster startup and definition search (Optional but recommended).

## <a name="android"></a>Android

Download the latest APK from the [Releases page](https://github.com/ChaosNyaruko/ondict/releases/latest) and install it on your phone.

> **Requirements**: Android 11+ (API 36 target). Enable "Install from unknown sources" in your phone settings if installing outside the Play Store.

### How it works

The Android app embeds the Go dictionary engine via [gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile). Native controls call Go directly for queries and autocomplete; a WebView renders dictionary entries. Paths and local stores are initialized on launch, while dictionary loading waits until setup is complete.

### Dictionary setup

1. Open the app and tap **Import Dict** (or the menu button)
2. Select your `.mdx` file from local storage
3. Set the dictionary type (e.g. `LONGMAN/Easy`, `MDX`)
4. Tap **Done** to return to search. On a fresh installation, the first imported dictionary loads without restarting the app. A SQLite cache is built in the background for subsequent launches.

Dictionary loading remains once per process; later changes to an already-loaded dictionary set are not hot-reloaded.

### Data storage

All user data (imported dictionaries, word bank, query history) is stored in the app's private storage and **survives app updates**. Only uninstalling the app removes the data.

## Using Docker and serving as a HTTP server in the container
**For your convenience, the config directory in the container is remapped/mounted to your host config directory, so all generated content(such as query history) will be dumped into this directory. No other pollution.**
### Local
```console
docker build . -t ondict
docker run --rm --name ondict-app --publish 1345:1345 --mount type=bind,source={your $HOME/.config/ondict},target=/root/.config/ondict  ondict
```
### Remote
```console
docker run --rm --name ondict-app --publish 1345:1345 --mount type=bind,source={your $HOME/.config/ondict},target=/root/.config/ondict  chaosnyaruko/ondict:latest
```
# A standalone MDX parser CLI tool
```console
go install github.com/ChaosNyaruko/ondict/cmd/dumpdict@latest
```
It is used to install a "standalone" CLI tool that can decode MDX files and dump them into a sqlite3 database file. See [schema](./schema.sql) for more (the "vocab" table). It can also decode MDD files and dump their static resources, such as audio and images, into Ondict's cache directory.

If you just want a decoder to parse your MDX files, this would be enough!

You can also choose the tokenizer used by the definition-search index:
```console
dumpdict -f path/to/dict.mdx -fts-tokenizer trigram
```
To pre-extract MDD resources for the web server:
```console
dumpdict -f path/to/dict.mdd
```
When you pass an MDX file, `dumpdict` also dumps a same-name `.mdd` file next to it if one exists. Directory mode scans for both `.mdx` and `.mdd` files.

MDD extraction is confined to the cache directory. Paths or symlinks that escape it are rejected with an error; resources extracted before an error are not rolled back.

# Usage
## Help
```console
ondict 
```
```console
ondict -h
```

## Examples
### Work as an HTTP server
A.K.A. Web mode, **recommended**.

This app can also serve as a HTTP server, allowing remote fetch and query, with cache and acceleration.
```console
ondict -serve -listen=localhost:1345 -e=mdx
```
Launch a http request
```console
curl "http://localhost:1345/?query=apple&engine=mdx&format=x"
```
Or just open your browser, visit localhost:1345 and you'll see!
<details> 
<summary>Web Mode</summary>
<img src="https://github.com/ChaosNyaruko/ondict/blob/main/assets/e1_mdx_web.gif" />
</details>

If you are visiting the URL with a web browser, setting format to "html" is recommended. The browser will automatically render a more beautiful page than it is in the "CLI" interface.

The HTML server home page now has two modes:
- Headword mode: jump directly to the entry page
- Definition mode: search the SQLite FTS index and browse result cards

The HTML server also includes a dedicated Word Bank page at `/words`.
Use the buttons on entry pages or definition search result cards to save words you want to learn, then open `/words` to review, revisit, or remove them.
Word Bank is stored separately from normal query history in the Ondict config directory.

The `/auth` history-review endpoint requires a login session from `/login`; unauthenticated requests redirect without returning history. This is not server-wide authentication. The built-in login credentials and cookie signing key are fixed in source, so keep the server private or enforce independent authentication at a reverse proxy before exposing it remotely.

### Merging databases (offline)

If you have multiple `wordbank.db` / `history.db` files from different machines (laptop + desktop, old phone + new phone), the `ondict merge` subcommand folds them into one with conflict resolution by `update_time` (last-writer-wins) and a per-row tombstone for deletions:

```sh
ondict merge wordbank --dst merged.db src1.db src2.db src3.db
ondict merge history  --dst merged.db src1.db src2.db [--dry-run]
```

Options may appear before, between, or after source paths. `--dry-run` previews the merge without applying row changes; `--dry-run=false` applies them. Use `--` before source paths that begin with `-`.

Dry-run still opens databases and may initialize or migrate their schemas; it is not a strictly read-only operation.

For history, the merged `count` is `MAX` across sources (idempotent: re-merging the same source twice is a no-op).

Wordbank merges use SQLite's `NOCASE` identity: ASCII case variants such as `Apple` and `apple` share one entry, while non-ASCII case variants remain distinct. Existing entries keep the destination's spelling; history word identity remains case-sensitive.

Each source-to-destination merge runs in a single SQLite write transaction, including conflict resolution. Concurrent sync pushes and local writes cannot overwrite the merge's snapshot; a failed merge rolls back that source's entire batch. Different source files and the wordbank/history databases remain separate transactions.

See [`docs/adr/0001-wordbank-history-sync.md`](docs/adr/0001-wordbank-history-sync.md) for the full design rationale.

### Cloud sync (self-hosted)

A long-running ondict instance (your home box, NAS, VPS) can act as a sync server so a phone, laptop, or browser-only setup can converge on the same Word Bank and history. Endpoints live under `/sync/v1` and use HTTP Basic Auth.

Server side (terminate TLS at your reverse proxy, e.g. Caddy / nginx):

```sh
export ONDICT_SYNC_USER=alice
export ONDICT_SYNC_PASSWORD='something-strong'
ondict -serve -listen=:1345 -sync-server -sync-data-dir=/var/lib/ondict/sync
```

Desktop client (one-shot or daemon):

```sh
export ONDICT_SYNC_USER=alice
export ONDICT_SYNC_PASSWORD='something-strong'
ondict sync --base-url https://sync.example.com                      # one-shot
ondict sync --base-url https://sync.example.com --loop 10m \
            --gc-tombstones-after 2160h                              # daemon, 90-day tombstone GC
```

Mobile (Android): `mobile.ConfigureSync(baseURL, user, pass)` followed by `mobile.Sync()` from your Activity. Native `mobile.QueryEntry()` records each non-blank lookup in the shared SQLite history store, including misses, so query counts and timestamps propagate upstream. Autocomplete and resource requests do not record history; history write failures do not block lookup.

For the full deployment / migration guide (including how to convert an existing
`~/.config/ondict/{wordbank,history}.db` into a sync user library), see
[`docs/sync-deployment.md`](docs/sync-deployment.md).

You can also deploy it on your server, as an upstream of Nginx/, or just exposing it with a suitable ip/port.

You can run `make serve` locally for an easy example. My front-end skill is poor, so the page is ugly and rough, don't hate it :(. 

There are still a lot of [TODOs](./todo.md), feel free to give me PRs and contribute to the immature project, thanks in advance.
### One-shot query
A one-shot query, it will take some time when you call it the first time, it needs some loading work.
It will launch an local server using unix domain socket.

#### online engine (you don't have to specify the -e option):
```console
ondict -q <word> [-e anything]
```
![Gif](./assets/e1_online.gif)
#### mdx engine (ldoce5):
```console
ondict -q <word> -e mdx
```
![Gif](./assets/e1_mdx.gif)

#### definition search (SQLite-backed MDX):
```console
ondict -q "kidney problem" -search-def -e mdx
```


### One-shot query, but from remote server
```console
ondict -q <word> -remote localhost:1345
```
![Gif](./assets/e1_mdx_remote.gif)

### A "repl" querier
```console
ondict -i -e mdx
```
input `.help` for commands that can be used.
![Gif](./assets/e1_mdx_interactive.gif)

### Work with Neovim
See [Integrated with Neovim](#neovim)
![Gif](./assets/e1_mdx_nvim.gif)

### For MacOS, work with [hammerspoon](https://www.hammerspoon.org)
![Gif](./assets/e1_mdx_hammerspoon.gif)

##### KNOWN BUGS:
If you use hammerspoon's "task" feature, i.e. "hs.task.new" and then "xx::start", some word queries will block the process, and can't see the result(because it hasn't returned yet), such as "test". But no such problems in real web mode, it only happens with hammerspoon. 

Don't know why yet, the same word queries also works normally in [Neovim integration](#neovim), which also uses Lua as its async runtime. So I guess maybe it has something to do with the implementation, and it might be a bug of hammerspoon.

##### WORKAROUND
Using hs.execute instead of hs.task(Be careful with the shell-escaping), which is a "synchronous" method of executing a task. Normal query is fast enough and you won't notice the difference and will see the result "immediately". See [](https://github.com/ChaosNyaruko/dotfiles/blob/mini/hammerspoon/init.lua#L90) for example

## FZF-like completion
The web completion endpoint supports two modes:

- Prefix mode (default): `GET /complete?prefix=app`
- FZF-like fuzzy mode: `GET /complete?prefix=apd&mode=fzf`

The fuzzy mode is implemented in-process and does not require the external `fzf` binary.

The definition results page is served at:
- `GET /search?query=heart+attack&mode=definition&format=html`

## Integrated with FZF (experimental)
```console
ondict -fzf
```
You should have [FZF](https://github.com/junegunn/fzf) installed and have your ondict server listening on localhost:1345 (for now, developing)
![Gif](./assets/ondict_fzf.gif)


## Configuration
`config.json` can include tokenizer settings for the definition-search index:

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

Supported tokenizer values:
- `unicode61`: default, best for English/token and phrase search
- `trigram`: useful for substring-style matching and some CJK scenarios, but queries shorter than 3 characters are limited

## <a name="neovim"> </a>How to use it in Neovim

### Installation
#### Use [lazy.nvim](https://lazy.folke.io/installation), Recommended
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

#### Manually
```console
cd ~/.local/share/nvim/site/pack/packer/start/
git clone https://github.com/ChaosNyaruko/ondict.git
cd ondict
go install .
```
### Mapping examples
```vimscript
nnoremap <leader>d <cmd>lua require("ondict").query()<cr>
vnoremap <leader>d <cmd>lua require("ondict").query()<cr>
```

```lua
vim.keymap.set("n", "<leader>d", require("ondict").query)
vim.keymap.set("v", "<leader>d", require("ondict").query)
```


# <a name="offline"></a>Offline dictionary files
Put dictionary files in $HOME/.config/ondict/dicts, support formats are:
- "key-value" organized pairs JSON files.
- MDX files, refer to [mdict](https://mdict.org) or [pdawiki](https://pdawiki.com/forum/).

# Configuration

## XDG_CONFIG_HOME convention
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
├── history.db        # SQLite query history (synced)
├── history.table     # human-readable append-only log (desktop only, not synced)
├── wordbank.db       # SQLite saved-word bank (synced)
└── sync/             # only present on the sync server
    └── <user>/
        ├── wordbank.db
        └── history.db
```
## An example of config.json 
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

## CSS loading

Each dictionary entry in `config.json` may carry an optional `"css"` field whose
value is the **stem** (no `.css` extension) of a CSS file located in the `dicts/`
directory.  When the server renders a dictionary entry as HTML it injects the
matching CSS inside a `<style>` block so that MDX-specific formatting is applied.

CSS is resolved for every dictionary in this priority order:

1. **Explicit `"css"` field** – e.g. `"css": "oald9"` loads `dicts/oald9.css`.
2. **Known-prefix auto-detect** – dict names containing `LDOCE5` automatically
   use `LM5style.css` without any config change.
3. **Global default** – the top-level `"default_css"` key in `config.json` is
   tried as a last resort, e.g. `"default_css": "LM5style"`.
4. **Nothing** – if no CSS is resolved, or the file does not exist, the entry is
   rendered without extra styles.

Example with a global default:

```json
{
  "default_css": "LM5style",
  "dicts": [
    { "name": "LDOCE5++ V 1-35", "type": "LONGMAN5/Online" },
    { "name": "oald9", "css": "oald9" }
  ]
}
```

# TODOs
There are still a lot of [TODOs](./todo.md), feel free to give me PRs and contribute to the immature project, thanks in advance.

# LICENSE
[LICENSE](./LICENSE)
