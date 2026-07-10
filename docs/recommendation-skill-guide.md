# 网易云音乐每日推荐 Skill 建议手册

> 面向对象：接手实施「每日推荐编排层」的同事。
> 本手册基于对上游 `NeteaseCloudMusicApi Enhanced` 的**真实实测**（网易云无官方文档，行为只能实测）与 `ncm-cli` change `recommendation-data-foundation` 提供的数据底座命令。
> 定位：**本手册指导的编排层在 `ncm-cli` 之外实现**（Agent / 脚本 / 上层服务），CLI 只负责提供瘦身 JSON 数据。

---

## 0. 一句话目标

用 `ncm-cli` 已有 + 本次新增的命令，凑齐「画像 → 候选 → 过滤 → 理由 → 负反馈」的完整闭环，给上游登录账号生成一份**更懂口味**的每日歌曲推荐。

所有命令服务**上游登录账号自己的数据**——推荐就是给服务端那个账号做的，不涉及多用户 cookie 问题。

---

## 1. 可用数据底座（命令清单）

### 1.1 画像层（我是谁 / 我爱什么）

| 命令 | 上游端点 | 信号类型 | 说明 |
|---|---|---|---|
| `like list` | `/likelist` | 长期偏好 | 红心歌，最强长期信号，但 ≠ 最近在听 |
| `playlist list` | `/user/playlist` | 主动整理意图 | 歌单名暴露审美结构（艺术家/场景/时代/作品体系） |
| `playlist tracks --id` | `/playlist/track/all` | 语境与顺序 | 歌单内歌曲，前几首常是「审美入口曲」 |
| `account recent` ⭐新 | `/record/recent/song` | **近期时间线** | 最近播放，含播放时刻 `played_at` |
| `account record --type week\|all` ⭐新 | `/user/record` | **播放高频** | 听歌排行，含 `play_count`（最强近期高频信号） |
| `account albums` ⭐新 | `/album/sublist` | 收藏结构 | 收藏专辑，印证「按作品整体听」习惯 |
| `account artists` ⭐新 | `/artist/sublist` | 收藏结构 | 收藏歌手，稳定关注的创作者谱系 |

### 1.2 候选生成层（给我更多歌）

| 命令 | 上游端点 | 说明 |
|---|---|---|
| `song similar --id` | `/simi/song` | 单曲相似扩展（易过窄，只做种子扩展别单用） |
| `artist similar --id` ⭐新 | `/simi/artist` | **相似歌手**，扩展艺术家谱系的关键 |
| `discover daily-songs` | `/recommend/songs` | 官方每日推荐（做对照，别照搬） |
| `discover fm` | `/personal_fm` | 私人 FM，即时算法流（数据量小需多次采样） |
| `discover new-songs` | `/personalized/newsong` | 推荐新歌 |
| `artist all-songs --id` | 歌手全集 | 挖高频歌手的冷门曲 |
| `discover toplist` | 榜单 | 大盘热度参照 |

### 1.3 决策辅助层（帮我筛 / 解释）

| 命令 | 用途 |
|---|---|
| `song get --id` | 歌曲详情、歌词、逐字歌词 → 解释推荐理由 |
| `album get --id` | 专辑曲目 → 收藏专辑的关联作品 |
| `artist get --id` | 歌手作品列表 → 谱系延伸 |
| `search suggest` / `search` | 按名找回歌曲 id |

### 1.4 负反馈层（把不喜欢写回上游）

| 命令 | 上游端点 | 说明 |
|---|---|---|
| `discover dislike --id --confirm` ⭐新 | `/recommend/songs/dislike` | 日推不喜欢，**只对今日日推现存歌生效** |
| `discover fm-trash --id --confirm` ⭐新 | `/fm_trash` | 私人 FM 垃圾桶 |

> ⭐新 = 本次 change 新增。

---

## 2. 推荐编排流程（建议五步）

```
┌─ 第一步：建立口味画像 ───────────────────────────────────────┐
│  聚合来源（按信号强度加权）：                                  │
│    1. account record --type week   → 近期高频（play_count 排序）│
│    2. playlist list + tracks       → 主动整理结构与顺序        │
│    3. like list                    → 长期偏好                  │
│    4. account albums / artists     → 收藏结构（作品体系/谱系） │
│    5. account recent               → 近期时间线（补充近期方向）│
│  产出：高频歌手 / 高频专辑 / 常见语言 / 代表歌单 / 作品体系    │
└──────────────────────────────────────────────────────────────┘
             │
┌─ 第二步：区分长期 vs 近期偏好 ───────────────────────────────┐
│  近期：account record(week) + account recent 优先             │
│  长期：like list + 自建歌单结构                                │
│  → 决定本次推荐偏「当下口味」还是「长期收藏」                  │
└──────────────────────────────────────────────────────────────┘
             │
┌─ 第三步：生成候选池 ─────────────────────────────────────────┐
│  · 红心/高频歌的 song similar                                  │
│  · 高频/收藏歌手的 artist similar → 再取其 all-songs 冷门曲    │
│  · 收藏专辑的关联作品（album get）                             │
│  · daily-songs 中与画像吻合的                                  │
│  · fm 多次采样中反复出现的风格                                 │
└──────────────────────────────────────────────────────────────┘
             │
┌─ 第四步：过滤 ───────────────────────────────────────────────┐
│  排除：已红心（like list）、已在自建歌单（playlist tracks）、  │
│        近期已反复听（account record/recent）、同歌手过度重复   │
│  优先：用户尚未系统听过的作品                                  │
│  ⚠️ 「已听过集合」上限见 §4 —— 不完整，需接受近似            │
└──────────────────────────────────────────────────────────────┘
             │
┌─ 第五步：生成理由 + 负反馈闭环 ──────────────────────────────┐
│  每首给简短理由，锚点用可验证事实（见 §5）                    │
│  用户不喜欢的 → discover dislike / fm-trash 写回上游          │
│  下次 daily-songs / fm 自动少推同类                            │
└──────────────────────────────────────────────────────────────┘
```

### 推荐权重建议

```
1. 近期高频（account record week + recent）   ← 最强「当下在听」
2. 自建歌单结构
3. 红心歌曲
4. 收藏专辑 + 收藏歌手
5. 歌单内歌曲顺序
6. 每日推荐 + 私人 FM
7. similar / artist similar 扩展
```

---

## 3. 统一输出契约

编排层建议把每个候选归一成如下结构（`ncm-cli` 各命令已输出瘦身 JSON，id 均为字符串）：

```json
{
  "id": "song_id",
  "name": "song_name",
  "artists": [{"id": "artist_id", "name": "artist_name"}],
  "album": {"id": "album_id", "name": "album_name"},
  "duration_ms": 0,
  "source": "liked|playlist|record|recent|daily|fm|similar|simi_artist|subscribed_album|subscribed_artist",
  "reason": "why this item matters"
}
```

---

## 4. ⚠️ 关键限制：「已听过集合」不完整

过滤要求「排除已系统听过」，但**上游没有「全部播放历史」接口**：

- `account recent` = 最近 N 条（时间线，非全量）
- `account record --type all` = 总榜（上游能给的**天花板**，仍是排行 Top 而非完整历史）
- `like list` ≪ 实际听过（红心是主动行为，远小于播放量）

**结论**：判断「听没听过」只能逼近，不能精确。用 `record(all)` + `like list` + 歌单做近似，并接受会漏掉「听过但没进榜、没红心」的歌。不要向用户承诺「绝对没听过」。

---

## 5. 推荐理由的可信锚点

**只用可验证事实做理由**，别靠歌名臆测风格：

| 锚点 | 数据来源 | 示例理由 |
|---|---|---|
| 近期高频 | `account record` 的 `play_count` | 「你本周单曲循环了 12 次的歌手的另一首作品」 |
| 相似歌手 | `artist similar` | 「和你收藏的 XXX 同一脉的独立乐队」 |
| 谱系补足 | 收藏歌手 + `artist get` | 「补足你收藏的 XXX 相邻时期的作品」 |
| 歌单气质 | `playlist tracks` 代表曲 + `song similar` | 「接近你『夜曲』歌单的气质」 |
| 收藏专辑关联 | `account albums` + `album get` | 「你收藏专辑的同厂牌关联作品」 |

> ❌ 风格/流派标签不可靠：实测**深度用户自建歌单的 `tags` 几乎全为空**（tags 是用户主动打的，而按作品体系整理的深度用户恰恰不打标签）。热门/运营歌单才有 tags。所以别指望从用户歌单 tags 提取风格，改用「相似歌手 + 播放频次」这类行为信号。

---

## 6. 实测陷阱清单（实施时必看）

> 以下全部经真实调用验证。踩错后果多为「上游返回 200 但语义不符」，被静默吞成假成功——比报错更危险。

| # | 端点 | 陷阱 |
|---|---|---|
| 1 | `/record/recent/song` | 歌曲对象在 `item.data`（**不是** `item.song`）；外层 `playTime` 是绝对毫秒时间戳（非时长）；`data` 外还有 `list`/`total` 包裹；`limit` 疑似不生效（传 2 返回 300，需客户端截断） |
| 2 | `/user/record` | 顶层**直接**是 `weekData`/`allData`（**无** `data` 包裹）；每项 `{playCount, score, song}`；`type=1` 周榜 / `type=0` 总榜；song 为**新版**结构（`ar`/`al`/`dt`/`alia`） |
| 3 | `/album/sublist` | 响应 `count`/`hasMore`/`data[]`；每项 `artists` 是**冗余旧版**歌手对象（含 img1v1/picId），需瘦身 |
| 4 | `/artist/sublist` | 空账号返回 `count=0`、无样本；歌手对象结构参照 `/simi/artist` |
| 5 | `/simi/artist` | `artists[]` 为**旧版**歌手结构，含 `alg` 算法标记；需瘦身冗余字段 |
| 6 | `/recommend/songs/dislike` | 成功返回 `data`=**替补进来的新歌**（不是被踩歌），**旧版**结构（`artists`/`album`/`duration`/`alias`），含 `position`（被替换位置）；**id 不在今日日推池时返回 HTTP/业务码 432「今日暂无更多推荐」**——这是语义码，别当上游错误。**只能对 `daily-songs` 现存 id 生效** |
| 7 | `/fm_trash` | 成功返回 `{songs,count,code:200}`；**不校验 id**，任意 id 均返回 200，写成功以自身响应为准 |
| 8 | 通用-id | 网易 id 是大整数，作为 JSON number 会精度丢失；`ncm-cli` 已强制转 string，编排层也须按字符串处理 |
| 9 | 通用-写缓存 | 写后即时读**不可靠**（`/likelist`、`/playlist/detail` 有数秒~更久读缓存）；写是否生效**以写端点自身响应为准**，别写完立刻读同资源来「确认」 |

---

## 7. 写操作安全（负反馈命令）

`discover dislike` / `discover fm-trash` 是**不可逆写**（网易无对应「撤销」端点）：

- 必须带 `--confirm` 才真正执行；`--dry-run` 只预览不写入。
- 编排层建议：**先 `--dry-run` 预览**，确认无误再 `--confirm`。
- 批量负反馈时注意 `dislike` 的 432 语义（歌不在今日池），逐条处理别整批当失败。
- 输出带 `mutating`/`dry_run` 标记，编排层据此判断是否真的改了上游状态。

---

## 8. 第二梯队（本次未纳入，供后续评估）

| 维度 | 未纳入原因 |
|---|---|
| 用户关注列表 `/user/follows` | 关注的是**社交用户**非歌手，推荐价值低；收藏歌手已由 `account artists` 覆盖 |
| 歌单 `tags` 单列命令 | 深度用户不打标签，画像无效（见 §5） |
| 心动模式 `/playmode/intelligence` | 属**播放流**语义，非推荐数据源，更像播放器功能 |

如后续要做更准的推荐，负反馈的**跨会话累积**（记住历史 disliked）值得投入，但需引入本地状态存储，超出当前 CLI 无状态定位。
