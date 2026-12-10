# MDX/MDD conventions and ondict support

[中文](mdx-conventions_zh.md)

MDX/MDD has no official specification. The conventions below are what MDict,
GoldenDict and dictionary authors commonly rely on. Each item says whether ondict
supports it today and where that is implemented.

Legend: ✅ supported · ⚠️ partial · ❌ not supported

## Inside entry content

| Convention | Meaning | ondict |
|---|---|---|
| `@@@LINK=target` | The whole record is a redirect to another entry. Used for inflections (`went` → `go`), spelling variants, and abbreviations. LDOCE5++ also uses it to point a word at its illustration entry, e.g. `apple` → `ldoce4188jpg`. | ⚠️ Rendered as a "See *target* for more" link (`util.ReplaceLINK`); the redirect is not followed automatically. When the target is an image entry (see below), the image itself is shown instead. |
| `entry://word` | Link to another entry. | ✅ Rewritten to `/dict?query=...` (`render.EntryHandler`). |
| `entry://word#anchor` | Link to an anchor inside another entry. | ✅ Anchor kept, trailing `__a` stripped. |
| `entry://#anchor` | Jump within the current entry. | ❌ No special case; it would become a query for an empty word. None of the tested dictionaries use it. |
| `sound://path.mp3` | Play an audio file stored in the MDD. | ✅ Converted to a `data-audio-src` trigger that plays in place (`render.SoundHandler`). |
| `bword://word` | Older entry-link scheme from Babylon/StarDict. | ❌ |
| Relative resources: `src="x.png"`, `href="x.css"`, `<script src="x.js">` | Resolved against the dictionary's MDD. | ⚠️ Images, audio and CSS are served from the MDD (`render.ImgHandler`, `MddFileHandler`). Dictionary scripts may load, but ondict does not depend on them and implements the needed behavior itself (e.g. `ShowImageHandler` + `dict.html` for LDOCE pictures). |

## File level

| Convention | Meaning | ondict |
|---|---|---|
| Record terminator | UTF-8 records usually end with `\r\n\0`. | ✅ `ReplaceLINK` relies on the trailing `\0`. |
| MDD keys | Start with a backslash and use backslash separators, e.g. `\media\english\breProns\doctor.mp3`. | ✅ `MDict.GetFile` tries both the backslash form and the raw name. |
| Case-insensitive resource names | MDict runs on Windows, whose filesystem ignores case, so dictionary HTML may say `Snd_UK.png` while the MDD key is `\snd_uk.png`. Readers such as GoldenDict match resource names case-insensitively. | ❌ Resource lookup is case-sensitive. Not an issue for the dictionaries tested so far. |
| Image entries | Some dictionaries store illustrations as MDX entries instead of MDD files: the key has the extension glued on (LDOCE5++ `ldoce4188jpg`) and the content is a hidden `<span base64="data:image/jpeg;base64,...">`. | ✅ `/ldoce4188.jpg` is served by decoding that entry when no MDD has the file (`sources.imageEntryFile`); `@@@LINK` to such an entry renders as a thumbnail that opens in the lightbox. |
| Multi-volume MDD | Large resource sets are split into `name.mdd`, `name.1.mdd`, `name.2.mdd`, … | ❌ Only `name.mdd` is read. |
| Sidecar CSS/JS | `name.css` / `name.js` next to `name.mdx` are the dictionary's stylesheet/script. | ⚠️ Every `.css` under the dicts directory is loaded and concatenated (`sources.loadAllCss`); sidecar JS is ignored. |

## Header attributes

| Attribute | Meaning | ondict |
|---|---|---|
| `GeneratedByEngineVersion` | File format version, `1.2` or `2.0`. | ⚠️ Only `2.0`; other versions abort decoding. |
| `Encoding` | Text encoding: UTF-8, UTF-16, GBK/GB18030, Big5. MDD is always UTF-16 keys. | ⚠️ UTF-8 and UTF-16 only. GBK/Big5 content is passed through undecoded. |
| `Encrypted` | Bit flags. `2`: keyword index encrypted (decryptable without a key). `1`: record header encrypted with a user registration code. | ⚠️ Bit `2` supported; bit `1` (registration code) not supported. |
| `Format` | `Html` or `Text`. | ⚠️ Everything is treated as HTML. |
| `StyleSheet` (with `Compact`/`Compat`) | Text-format dictionaries put markers like `` `1` `` in content; StyleSheet maps each number to a pair of opening/closing HTML tags. | ❌ Parsed but not applied. |
| `KeyCaseSensitive` | Whether lookups are case sensitive. | ⚠️ Parsed but ignored; lookups are always case-insensitive (IExact / SQLite `NOCASE`). |
| `StripKey` | Whether punctuation and spaces are stripped from keys before lookup. | ❌ |

## Notes

- Dictionaries in daily use (LDOCE5++, Longman Easy, OALD9) are HTML, UTF-8,
  engine 2.0, and use only the supported conventions above. The unsupported
  items matter mainly when adding other dictionaries.
- LDOCE5++ has 184 image entries and 818 `@@@LINK` records pointing words
  at them (e.g. `apple` → `ldoce4188jpg`, the "fruit" plate).
