# CLAUDE.md

本文件给 Claude Code 在 `ncm-cli` 仓库工作时提供指引。

定位、架构、能力、快速开始、输出契约等**可从代码和 [README.md](./README.md) / `openspec/` 读到的事实**不在这里重复。这里只记录 **读代码看不出、但必须知道的陷阱和规范**。

---

## 关联仓库（改动时要回查的真源）

本项目无本地姐妹仓库或共享库。唯一真源是远程上游服务：

- **`neteasecloudmusicapienhanced/api-enhanced`**（远程，非本地）—— https://github.com/neteasecloudmusicapienhanced/api-enhanced
  - 承载所有端点的实际行为（响应结构、错误码、缓存策略）。网易云无官方 CLI/文档，端点行为**只能实测**得出。
  - 新接触一个上游端点时：先真实 curl 一次，确认响应结构、`code` 位置、字段实际值，再写 client/transform。不要凭端点名猜结构——下面每条陷阱都是"名字看着直白、实际反直觉"踩出来的。

---

## 反直觉 / 易错的陷阱

> 下列全部经真实调用验证。踩错的后果多为"上游返回 200 但语义不符"，被静默吞成假成功——比报错更危险。

### ① 写端点必带**唯一** `timestamp`，否则命中激进缓存

`/like`、`/playlist/tracks` 等写端点不带 `timestamp` 时响应/执行会 stale；且 timestamp 必须**每次唯一**，复用过的值会命中缓存返回旧结果。client `setNoCache` 注入 `time.Now().UnixMilli()`，新增写端点务必调用它。

### ② `unlike` 不能用 `/like?like=false`

`/like?like=false` 返回 `code:200` 但歌曲**仍在红心歌单**（多次实测含间隔重试均如此）。取消喜欢必须走 `/playlist/tracks` `op=del`，pid 由 `/user/playlist` 中 `specialType==5` 定位红心歌单。

### ③ `reorder` 的 `ids` 必须是 **JSON 数值数组**，不是逗号分隔

`/song/order/update` 与 `/playlist/order/update` 的 `ids` 必须传 JSON 数值数组 `[123,456]`；逗号分隔字符串会被网易拒（分别报「传入的歌曲ID错误」「请求参数错误」），字符串数组也不行。client 把 string id 解析为 `int64` 再 marshal。曾因只测逗号分隔误判端点不可用而降级。

### ④ `/playlist/tracks` 的 code 藏在 `body.code`，不在顶层

响应形如 `{"status":200,"body":{"code":N,"message":...}}`，实际业务码在 `body.code`（与其它端点不同）。必须用 `ensureTracksOK` 校验，否则非 200 会被当成功吞掉。`op=add` 重复返回 `body.code=502`「歌单内歌曲重复」。

### ⑤ 部分端点返回**旧版字段结构**，需单独适配

`/simi/song`、`/personal_fm`、`/personalized/newsong` 返回旧版结构（`artists` / `album` / `duration` / `alias`），而非主流端点的 `ar` / `al` / `dt` / `alia`。transform 复用同一套旧版适配器处理这三个端点，新增端点前先确认它用哪套结构。

### ⑥ id 一律转 string

网易 id 是大整数（如 `109951166209276274`），作为 JSON number 在 jq/JS 中会精度丢失。所有对外 id 字段强制转 string。写命令接收 id 时同理按字符串处理，再按端点要求转型（见陷阱 ③）。

### ⑦ NOT_FOUND 需多路判断，没有统一信号

"资源不存在"上游有三种表现：`/album?id=` 返回 **HTTP 404**；`/playlist/detail`、`/artist/detail`（长 id）返回 `code:404` + 对象 null；`/artist/detail`（短 id）返回 `code:200` + **占位对象**（name 含 "unknown"、各 count 全 0）。判 NOT_FOUND 要同时覆盖这三路。

### ⑧ `/song/url/v1` 过期字段是相对秒 `expi`，须换算绝对时间

url 端点的过期字段是 `expi`（相对当前的剩余秒数，实测约 1200s），不是绝对时间戳。transform 须 `请求时刻 + expi` 换算为绝对 `expire_at` 再交付，否则下游无法判断 url 何时失效。

### ⑨ `/album` 高频并发触发瞬态 HTTP 405

短时高频并发拉 `/album`（如重排时按 distinct 专辑回填 `publishTime`）会被上游限流回 **405**（非 404）。cmd `enrichPublishTimes` 用信号量限并发 3 + 失败退避重试解决。批量拉专辑类新逻辑须沿用限并发，不要无限制 fan-out。

### ⑩ 写后即时读验证不可靠

`/likelist`、`/playlist/track/all`、`/playlist/detail` 有数秒~更久的读缓存。写是否生效**以写端点自身响应为准**，不要写完立刻读同资源来"确认"（会读到旧值误判失败）。reorder 类写后读延迟约 10s。

### ⑪ `playlist add-song` 自动反转 + 非空追加 prepend 限制

`/playlist/tracks` `op=add` 多首时**逐首 prepend 到歌单头部**，传入 `[a,b,c]` 歌单变 `[c,b,a]`。`playlist add-song` 已在 cmd 层**默认反转** `--song-ids`，保证「传正序得正序」（**仅限新歌之间**），单首无影响；调用方已手动反序时加 `--no-reverse` 跳过。输出带 `written_order`（实际发上游顺序）与 `order:"preserved"` 可核对。

但非空追加时**新歌全在歌单头部**（上游 prepend 限制，已实测），默认反转**无法把新歌放到尾部**——只能保证新歌之间顺序。追加到尾部须改用 `playlist reorder-songs`。此外 `mutating:true` 仅代表请求被上游接受、不代表已落盘（登录态失效时可能静默不写入，见陷阱 ⑩），输出 `hint` 引导用 `playlist get` 的 `track_count` 交叉确认。`--id` 为目标歌单主 flag，`--pid` 为等价 alias。

---

## 添加新命令的三层链路（不要跳层）

新增一条命令必须贯穿三层，职责严格分离：

1. **`internal/client/<resource>.go`** —— 只管 HTTP：拼 path/query/form、调 `Get`/`Post`、复用 `parseResp` 及对应的 `ensureOK`/`ensureTracksOK` 校验。写端点必须 `setNoCache`。返回上游 raw，**不做字段瘦身**。
2. **`internal/transform/<resource>.go`** —— 只管瘦身与字段翻译：id 转 string（陷阱 ⑥）、`fee` 魔数翻译为语义值、旧版结构适配（陷阱 ⑤）、时间换算（陷阱 ⑧）。不发 HTTP。
3. **`cmd/<resource>.go`** —— 只管命令解析与编排：注册 flag、`--raw` 分流（直出 client raw）、写命令走 `guardWrite` + `renderMutation`、多资源并发编排（限并发，陷阱 ⑨）。

写命令额外规范：必须 `addWriteFlags` 注册 `--confirm`/`--dry-run`，进入 RunE 先 `guardWrite`，产出经 `renderMutation` 打 `mutating`/`dry_run` 标记。安全模型细节见 [openspec/specs/cli-foundation/spec.md](./openspec/specs/cli-foundation/spec.md)。

---

## 开发工作流

- **OpenSpec** —— `/opsx:explore` → `/opsx:propose` → `/opsx:apply` → `/opsx:archive`。变更契约在 [openspec/specs/](./openspec/specs/)，路线图在 [openspec/ROADMAP.md](./openspec/ROADMAP.md)。
- **上游行为靠实测**：新端点/新字段行为不确定时，先真实 curl 验证再写代码，不猜（本文件所有陷阱都是猜错踩出来的）。
