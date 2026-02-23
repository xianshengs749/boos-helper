# Boos Helper 新人入门指南

## 1. 项目是什么

Boos Helper 是一个运行在 Boss 直聘网页上的浏览器扩展，目标是降低重复投递成本、提升筛选效率，核心技术栈是 **WXT + Vue 3 + Pinia + Element Plus**。

## 2. 代码库整体结构

- `src/entrypoints/`
  - `content.ts`：注入 content script，并挂载主世界脚本。
  - `main-world.ts`：真正运行在页面上下文里的入口，按路由分发页面逻辑并挂载 UI。
  - `background.ts`：后台进程入口，提供 cookies / storage / request / 通知能力。
- `src/pages/zhipin/`
  - `index.ts`：在目标页面插入扩展容器、去广告、启动页面级逻辑。
  - `components/Ui.vue`：页面主 UI，负责初始化配置、用户信息、职位列表、分页器等。
  - `hooks/`：分页、投递等与页面行为耦合的逻辑。
- `src/stores/`
  - `conf`：筛选/投递配置，含版本迁移、导入导出、保存/重置。
  - `jobs`：职位列表与卡片数据管理。
  - `user`：用户信息、账号切换、简历信息组装。
- `src/composables/`
  - `useApplying/`：投递前后处理流水线（过滤 + 地址 + AI + 打招呼）。
  - `useModel/`：LLM 抽象层（OpenAI、自签名/VIP 模型封装）。
  - `useStatistics.ts`：当日与历史统计。
- `src/message/`
  - content/background/inject 三端通信桥接层（基于 `comctx`）。
- `src/utils/`
  - DOM 获取、日志、请求、地图能力、深拷贝与 merge 等通用工具。

## 3. 关键运行链路（建议先掌握）

1. 浏览器扩展加载后，`content.ts` 注入 `main-world.js`。
2. `main-world.ts` 读取页面路由：在职位相关页面加载 `src/pages/zhipin`，并挂载右上角扩展入口 `App.vue`。
3. `Ui.vue` 初始化：配置、用户、模型、签名信息、职位列表、分页器。
4. 投递流程走 `useApplying` 的 pipeline：从简单字段过滤到卡片拉取、地址计算、AI 过滤、招呼语生成。
5. 所有跨上下文能力（cookie、storage、request、notification）通过 `src/message` 转发到 background 执行。

## 4. 对新人最重要的知识点

- **扩展上下文边界**：页面脚本、content script、background 的能力不同；跨域请求和 cookie 操作必须走 background。
- **配置是强状态中心**：`useConf` 负责默认值合并、版本迁移、账号绑定；很多“看起来是 bug”的问题本质是配置状态不一致。
- **投递逻辑是可组合流水线**：`useApplying` 把规则组合成 before/after 处理器，适合做可控增量开发。
- **与 Boss 页面耦合较重**：`elmGetter` 选择器依赖页面结构，页面改版时优先检查这部分。
- **账号切换是 cookie + 配置 + 统计联动**：`useUser` 与 `message/background` 协作完成账号快照与恢复。

## 5. 推荐学习路径（2~5 天）

### Day 1：跑通项目 + 看入口
- 安装依赖并本地运行（`pnpm install`、`pnpm dev`）。
- 从 `wxt.config.ts`、`src/entrypoints/*` 画出启动流程图。

### Day 2：读页面层
- 通读 `src/pages/zhipin/index.ts` 与 `components/Ui.vue`。
- 明确“页面 DOM 改造”与“扩展 UI”各自负责什么。

### Day 3：读状态层
- 深读 `stores/conf`、`stores/jobs`、`stores/user`。
- 搞懂：配置如何持久化、职位数据如何补全、账号切换如何恢复历史状态。

### Day 4：读投递流水线
- 阅读 `useApplying/index.ts` + `handles.ts`。
- 对每个过滤器记录输入/输出与失败信息，建立“规则执行顺序”的心智模型。

### Day 5：做一个小改动
- 示例：新增一个简单过滤条件，串到 pipeline，并在 `Ui.vue` 加对应配置。
- 最后执行 `pnpm check` 与 `pnpm lint`。

## 6. 新人开发建议

- **先小改动再重构**：该项目与目标网站耦合高，先验证行为正确再抽象。
- **保持错误信息可读**：筛选失败提示直接影响用户排障效率。
- **优先补“可观测性”**：新增功能时加日志和状态展示，减少“无反馈”的黑盒感。
- **提交尽量原子化**：每个 PR 只做一件事（如只改某个过滤器）。
- **回归重点场景**：职位列表加载、分页、批量投递、账号切换、AI 过滤。

## 7. 常见排查清单

- 页面结构变化：DOM 选择器失效（先看 `elmGetter` 相关调用）。
- 配置异常：确认是否使用了旧版本导入数据（查看 `conf` 迁移逻辑）。
- 请求失败：检查是否误在页面上下文直连，应该改走 background `request`。
- 账号问题：确认 cookie 是否保存/恢复成功，及 userId 是否匹配。
