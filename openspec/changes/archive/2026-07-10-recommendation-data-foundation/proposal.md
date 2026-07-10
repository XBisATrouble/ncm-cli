## Why

Agent 想给用户做「更懂口味」的每日歌曲推荐，当前 `ncm-cli` 只暴露了红心、歌单、每日推荐、私人 FM、相似歌曲等维度，缺三根关键支柱：**近期播放（当下在听什么）、播放高频（反复听什么）、收藏结构（主动收藏的专辑/歌手）**，且没有负反馈通道（只能加分不能减分）。这些维度上游均已提供且经实测坐实，补齐后推荐链路即可闭环（画像 → 扩展 → 解释 → 负反馈）。

所有新命令服务**上游登录账号自己的数据**——推荐场景就是给服务端那个账号做的，不涉及多用户 cookie。

## What Changes

- **account recent**（读）：新增最近播放时间线命令，走 `/record/recent/song`。歌曲对象在 `item.data`（非 `.song`），外层 `playTime` 是绝对毫秒时间戳。cmd 注册 flag → client 拼 query → transform 瘦身（id 转 string、新版 `ar/al/dt` 结构、`playTime` 保留为播放时刻）。
- **account record**（读）：新增播放排行命令，走 `/user/record`，`--type week|all` 映射上游 `type=1|0`。顶层直接是 `weekData`/`allData`（无 `data` 包裹），每条 `{playCount, score, song}`；`playCount`（听歌次数）是最强高频信号。transform 保留 `playCount/score` 并瘦身 `song`。
- **account albums**（读）：新增收藏专辑命令，走 `/album/sublist`。响应含 `count/hasMore/data[]`，每条 `{id,name,artists,size,subTime}`；`artists` 是冗余旧版歌手对象，transform 须瘦身。
- **account artists**（读）：新增收藏歌手命令，走 `/artist/sublist`。响应 `count/hasMore/data[]`；歌手对象结构参照 `/simi/artist`（空账号返回 count=0，无样本时按该结构实现）。
- **artist similar**（读）：新增相似歌手命令，走 `/simi/artist?id=`，用于从收藏/高频歌手扩展艺术家谱系。返回 `artists[]` 为旧版歌手结构含 `alg` 算法标记，transform 瘦身冗余字段（img1v1/picId 等）。
- **discover dislike**（写）：新增「日推不喜欢」命令，走 `/recommend/songs/dislike?id=`。**受 `--confirm`/`--dry-run` 门控**，产出经 `renderMutation` 打 `mutating`/`dry_run` 标记，client 写端点须 `setNoCache`。成功返回 `data`=替补新歌（旧版结构，含 `position`）；id 不在今日日推池时上游返回业务码 **432「今日暂无更多推荐」**，须单独识别为语义错误而非 UPSTREAM_ERROR。
- **discover fm-trash**（写）：新增「FM 垃圾桶」命令，走 `/fm_trash?id=`。**受 `--confirm`/`--dry-run` 门控**，`setNoCache`。成功返回 `{songs,count,code}`；不校验 id 是否在当前 FM 流，任意 id 均返回 200，写成功以自身响应为准。
- **docs 手册**：在 `docs/` 下新增《网易云音乐每日推荐 skill 建议手册》，面向同事实施上层推荐编排（画像聚合、候选生成、过滤、理由生成），基于本 change 提供的数据底座命令，不改动 CLI 代码。

## Capabilities

### New Capabilities
- `discover-write`: 每日推荐/私人 FM 的负反馈写操作能力，覆盖 `discover dislike`（日推不喜欢）与 `discover fm-trash`（FM 垃圾桶），含写门控（`--confirm`/`--dry-run`）、`setNoCache` 与 432 业务码识别契约。

### Modified Capabilities
- `account-read`: 新增 `account recent`、`account record`、`account albums`、`account artists` 四条只读命令的行为契约（近期播放、播放排行、收藏专辑、收藏歌手），均服务上游登录账号自身数据。
- `artist-read`: 新增 `artist similar` 相似歌手只读命令的行为契约。

## Impact

- **受影响 spec**：新增 `discover-write`；修改 `account-read`、`artist-read`。
- **cmd 层**：`cmd/account.go`（+4 只读命令）、`cmd/artist.go`（+similar）、`cmd/discover.go`（+2 写命令，走 `guardWrite`/`addWriteFlags`/`renderMutation`）。
- **client 层**：`internal/client/account.go`（record/recent、album/sublist、artist/sublist）、`internal/client/artist.go`（simi/artist）、`internal/client/discover.go`（dislike、fm_trash，`setNoCache`）；`parseResp`/`ensureOK` 可能需扩展识别 432 业务码。
- **transform 层**：`internal/transform/account.go`、`artist.go`、`discover.go`。复用陷阱⑤旧版结构适配器（dislike/simi-artist/album-sublist 的歌手对象均为旧版）；id 一律转 string（陷阱⑥）。
- **docs**：新增 `docs/` 推荐 skill 建议手册（无代码影响）。
- **无破坏性变更**：全部为新增命令，不改动既有命令契约。
