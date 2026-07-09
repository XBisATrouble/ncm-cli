# ncm-cli Roadmap

> 网易云音乐 CLI，**面向 Agent 使用**（非人类交互）。定位：整理歌单、整理账号、获取音乐信息。

## 定位与设计原则

- **纯信息层**：CLI 只做 `API → 结构化 JSON` 的转换，不内置播放器；播放地址（`song/url`，20 分钟有效期）作为数据交付给下游。
- **命令范式**：`ncm-cli <resource> <action> [flags]`（gh 式，资源在前）。选型理由见下方「命令范式：为什么选 gh 式」。
  - **标准动词约定**：每个资源都优先用统一动词 `get` / `list`，资源专属动作才另起名（如 `playlist add-song` / `playlist reorder-songs` / `account checkin`）。既保留 gh 的归属感，又保留跨资源的动词一致性。
  - **长选项优先，不靠位置参数**：`ncm-cli song get --id 123 --fields url,lyric`，而非 `ncm-cli song get 123 url lyric`（Agent 记错位置顺序的风险高）。
  - **写操作 `--confirm` 预声明**：不用交互式 y/n 弹窗（Agent 无法回车会卡死），改为命令内直接带 `--confirm`。
- **输出瘦身**：默认输出精简字段（Agent 上下文昂贵），`--raw` 给全量；统一 `{"data": ...}` / `{"error": {"code","message"}}` 包裹，exit code 区分成败。
- **附属信息合并**：`get song <id> --fields lyric,url,detail`，一次调用打包返回，减少 Agent 往返。
- **副作用分层（安全模型）**：纯读命令可放心批量调用；写操作（删歌单、清垃圾桶等）需安全标记 —— JSON 输出标 `"mutating": true`，且默认需 `--confirm`。
- **配置**：上游地址由调用方通过 `--upstream` flag 或 `NCM_UPSTREAM` 环境变量提供（不写死，避免泄露私有部署地址）；cookie / 登录态由服务端保管，CLI 不管理。

## 关键洞察

1. **按副作用分层**，而非只按资源分 —— Agent 最需要的边界是"这条命令改不改我的账号"。
2. **"整理歌单"的灵魂是「调整歌单顺序」「调整歌曲顺序」两个被埋没的接口** —— 重排（按心情/BPM/年代）是人肉极痛、Agent 极爽的事，应作为写阶段的亮点。
3. **云盘是隐藏高价值域** —— 管理用户私有上传音乐，无版权/可用性坑，适合作独立后期 change。

## 命令范式：为什么选 gh 式（`<resource> <action>`）

以 **Agent 视角**（而非人类审美）对比 k8s 式 `<action> <resource>` 与 gh 式 `<resource> <action>`：

| 维度（Agent 关心的） | k8s 式 | gh 式 |
|---------------------|--------|-------|
| 猜对命令的顺序 | 需先想动词（最不确定） | 先定资源再定动作，贴合"关于某对象我要做某事"的意图流 ✓ |
| 资源专属动作（reorder/add-song/checkin） | 硬塞进全局动词表，畸形且有歧义 | 天然归属到资源下，无歧义 ✓ |
| help 可发现性 | 一张"动词×资源"大表，需全扫 | `<resource> --help` 分层披露，省 token ✓ |
| 与训练语料一致 | k8s 近乎孤例 | gh/aws/stripe/docker 主流 ✓ |

**决定性理由**：能力表里存在大量资源专属动作（`reorder` / `add-song` / `remove-song` / `checkin` / `lyric-word`），k8s 式无法自然安放（`checkin` 甚至没有 resource）；gh 式让它们各归其位。且 Agent 的意图流天然是"先锁定资源，再选动作"。

**gh 式的代价（动词发散）用「标准动词约定」化解**：所有资源强制优先用 `get`/`list`，专属动作才另起名 —— 既有归属感，又保留动词一致性。

## 能力域全景（底层 API：NeteaseCloudMusicApi Enhanced，~100+ 端点）

| 域 | 读能力 | 写能力 | 优先级 |
|----|--------|--------|--------|
| 🟢 song | 搜索/详情/url/歌词/逐字歌词/相似 | — | P1 |
| 🟢 search | 综合/建议/热搜/多重匹配 | — | P1 |
| 🟢 artist | 详情/热门50/全部歌曲/专辑/相似 | 收藏歌手 | P1(读) |
| 🟢 album | 详情/内容/新碟上架 | 收藏专辑 | P1(读) |
| 🟢 discover | 每日推荐(歌/单)/私人FM/推荐新音乐/榜单 | 日推不感兴趣 | P1(读) |
| 🟡 playlist | 用户歌单/详情/全部歌曲/相关 | 新建/删除/收藏/加删歌/**重排**/改名描述标签 | P1(读)+P3(写) |
| 🟡 account | 登录状态/详情/账号信息/等级/绑定 | 更新信息/头像 | P1(读) |
| 🟡 like | 红心歌曲列表 | 喜欢/取消/垃圾桶 | P1(读)+P3(写) |
| 🟡 history | 播放记录/历史评论 | — | P2 |
| 🟡 behavior | — | 签到/听歌打卡/提交播放状态 | P4 |
| 🔵 cloud | 云盘列表/详情/歌词 | 上传/删除/信息纠正 | P4 |
| ⚪ social/media | 评论/动态/关注/MV/视频/电台 | 各类互动 | 暂不做 |

## 交付阶段

```
Phase 1  🟢🟡 完整只读链路 (本次 change)
         - 音乐信息读：search / get song(--fields lyric,url,detail) / artist / album / discover
         - 歌单读：list / get playlist / 全部歌曲
         - 账号读：account status/detail / like list
         - 交付骨架：cmd 层 → client 层 → transform 层(瘦身) → JSON 契约 → 机器可读错误
         - 目标：把整个只读链路串通并验证

Phase 2  🟡 写操作骨架 + 歌单增删
         - 引入副作用安全模型（mutating 标记 / --confirm）
         - playlist: create / delete / add-song / remove-song
         - like: 喜欢 / 取消喜欢

Phase 3  🟡 歌单重排（整理亮点）
         - playlist reorder（调整歌单顺序）
         - song reorder（调整歌曲顺序）
         - 改名 / 描述 / 标签

Phase 4  🔵 云盘管理 + 播放行为
         - cloud: list / upload / delete / correct
         - behavior: 签到 / 听歌打卡 / 私人FM

暂不做   ⚪ 社交/评论/MV/视频/电台 —— 与"整理型 Agent"定位不符
```

## Phase 1 JSON 契约（已定稿）

### 两条原则

- **原则 A — 字段服务于"下一步动作"，不服务于"展示"**：Agent 要的是能喂给下一条命令的东西（主要是各种 `id`），不是封面/播放量/粉丝数。每个精简对象必须带能串联链路的 id。
- **原则 B — `id` 一律字符串**：网易 id 是大整数（如 `109951166209276274`），JSON number 在 jq/JS 中精度会丢。所有 id 强制转 string。

### 四点关键决策

1. **`fee` 翻译**为语义值：`"free" | "vip" | "paid" | "nonmember"`（原始魔数 0/1/4/8 不直接暴露）。
2. **逐字歌词分离**：`--fields lyric` 只给 LRC；逐字歌词（yrc）走 `--fields lyric-word`（体量大，不默认塞上下文）。
3. **时长保留原生毫秒**：统一字段 `duration_ms`，不做秒换算。
4. **`like list` 只返 `song_ids`**：命令职责单一，要详情自行 `song get` 批量拉。

### 各资源精简 schema

```
song (search / detail)
  { id, name, artists:[{id,name}], album:{id,name}, duration_ms, fee, alias? }
song --fields url    → { id, url, br, size, expire_at }
song --fields lyric  → { lyric(LRC), has_translation, translation? }
song --fields lyric-word → { yrc(逐字) }

playlist (list / detail)
  { id, name, track_count, creator:{id,name}, is_own }   # is_own: 我创建 vs 收藏
playlist 全部歌曲 → { tracks: [song 精简对象...] }        # 复用 song schema

artist  { id, name, alias, album_count, mv_count }
        --fields hot-songs / all-songs / albums
album   { id, name, artist:{id,name}, publish_time, track_count, tracks? }
account { user_id, nickname, vip_type, level, playlist_count, follows, followeds }
like list → { song_ids: [...] }
```

### 统一输出包裹

```
成功: { "data": <payload> }                              exit 0
失败: { "error": { "code": <str>, "message": <str>, "hint"?: <str> } }  exit != 0
```

- `code` 为机器可读字符串（如 `NOT_LOGGED_IN` / `NOT_FOUND` / `UPSTREAM_ERROR`），Agent 可据此写分支。
- `hint` 可选，给 Agent 自我修正的提示。

## 待定 / 后续再议

- 写操作安全模型的具体形态（`--confirm` vs 交互确认 vs dry-run）—— Phase 2 开始前敲定。
- `--fields` 的默认值：`get song <id>` 默认返回 `detail`，`lyric`/`url` 按需加（url 有时效、lyric 占上下文）。
- 精简字段的具体 schema（每个资源吐哪些字段）—— Phase 1 设计阶段定契约。
