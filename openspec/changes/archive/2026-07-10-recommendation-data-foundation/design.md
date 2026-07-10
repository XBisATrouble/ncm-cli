## Context

`ncm-cli` 已具备红心、歌单、每日推荐、私人 FM、相似歌曲等只读维度与红心/歌单写能力，三层链路（cmd → client → transform）与写安全模型（`--confirm`/`--dry-run`/`renderMutation`）已成型。本 change 补齐推荐所需的三根数据支柱（近期播放、播放高频、收藏结构）与负反馈闭环，全部服务上游登录账号自身数据。

所有涉及的上游端点已实测坐实（网易云无官方文档，行为只能实测）。上层推荐编排（画像聚合、候选生成、过滤、理由）不在 CLI 内实现，而是以《每日推荐 skill 建议手册》交付同事，基于本 change 的命令做外部编排。

## Goals / Non-Goals

**Goals:**
- 新增 5 条只读命令（`account recent`/`record`/`albums`/`artists`、`artist similar`）与 2 条负反馈写命令（`discover dislike`/`fm-trash`），严格遵循既有三层链路与写安全模型。
- 输出统一为瘦身 JSON，id 一律转字符串（陷阱⑥），复用既有 song/artist/album 精简结构与分页元信息。
- 正确处理实测发现的反直觉行为（见 Decisions），避免「200 但语义不符」被静默吞成假成功。
- 交付 `docs/` 推荐 skill 建议手册，让同事无需读源码即可实施上层编排。

**Non-Goals:**
- 不实现推荐编排层（画像/候选/过滤/理由聚合）——由手册指导同事在 CLI 之外实现。
- 不纳入 `user follows`（关注的是社交用户非歌手，推荐价值低）、歌单 `tags` 单列命令（深度用户不打标签，画像无效）、心动模式（播放流语义非推荐数据）。
- 不引入本地状态存储；负反馈直接写上游，不在 CLI 侧记忆 disliked 集合。

## Decisions

### D1：新命令归属 `account`（方案 A）
`recent`/`record`/`albums`/`artists` 读的都是「上游登录账号自己」的数据，语义统一，集中挂 `account` 子命令而非分散到 `album subscribed`/`artist subscribed`。`artist similar` 是「按歌手扩展」的查询语义（吃 `--id`），归 `artist` 更自然。
- 备选：分散到各资源命令下。否决理由：收藏类命令本质是「我的画像数据」，与 `album get <id>`（查任意专辑）语义不同，混在一起会误导。

### D2：432 业务码单独识别
`/recommend/songs/dislike` 对不在今日池的 id 返回 HTTP 432 + `{code:432,message:"今日暂无更多推荐"}`。现有 `parseResp` 会把非 200 HTTP 笼统映射成 `UPSTREAM_ERROR`，丢失语义。决定在写路径识别 432，携带上游 message 返回，让 Agent 知道「该歌不在今日池」而非「上游挂了」。
- 备选：沿用 UPSTREAM_ERROR。否决理由：违反「不把有语义的失败吞成通用错误」原则。

### D3：dislike/simi-artist/album-sublist 复用旧版结构适配器（陷阱⑤）
实测三者歌曲/歌手对象均为旧版结构（`artists`/`album`/`duration`/`alias`，非 `ar`/`al`/`dt`/`alia`）。复用既有旧版适配器（同 `/simi/song`、`/personal_fm`、`/personalized/newsong`），不新造。`record/recent` 与 `user/record` 的 song 是新版结构，用主流适配器。
- 每个端点实现前先确认它用哪套结构（陷阱⑤）。

### D4：写命令走完整写安全模型
`dislike`/`fm-trash` 均经 `addWriteFlags` 注册 `--confirm`/`--dry-run`，RunE 先 `guardWrite`，client 侧 `setNoCache` 注入唯一 timestamp（陷阱①），产出经 `renderMutation` 打 `mutating`/`dry_run`。二者上游均无「撤销」端点，属不可逆写，`--dry-run` 尤其重要。

### D5：字段命名与分页
沿用既有瘦身约定：`played_at`（record/recent 的绝对播放时刻）、`play_count`/`score`（user/record）、`sub_time`（收藏时间）、`track_count`（专辑曲目数 size）。列表类命令沿用既有 `page` 子对象分页元信息（收藏专辑/歌手带 `count`/`hasMore`）。

## Risks / Trade-offs

- **[record/recent 的 `limit` 疑似不生效]**（实测传 2 返回 300）→ 不依赖上游 limit 分页，transform/cmd 侧按 `--limit` 客户端截断，并在实现时复测确认。
- **[artist/sublist 空账号无样本]**（当前账号 count=0）→ 歌手对象结构参照 `/simi/artist` 与 `/album/sublist` 内嵌歌手实现；实现阶段找有收藏歌手的时机复测坐实。
- **[dislike 不可逆污染偏好]** → 强制 `--confirm`；手册中提示同事编排时优先 `--dry-run` 预览。
- **[写后即时读不可靠]**（陷阱⑩）→ 写成功以写端点自身响应为准，手册明确禁止写完立即读同资源来「确认」。
- **[user/record 需 uid + 登录态]** → 服务上游登录账号，uid 取 `/user/account` 的登录账号 id；无需用户显式传 uid。

## Migration Plan

- 纯新增命令，无破坏性变更，无数据迁移。
- 上游端点已全部实测可用；实现后按 CLAUDE.md 三层规范补单测（transform 层瘦身与 id 转 string 优先覆盖）。
- 回滚：新增命令彼此独立，可按命令粒度回退。

## Open Questions

- `account artists` 歌手精简对象的最终字段集，待实现阶段拿到非空样本后与 `artist get` 输出对齐。
- 手册中「候选过滤」依赖的「已听过集合」上限：`user/record` 的 allData（总榜）是上游能提供的天花板，手册需说明这是近似而非完整播放史。
