# 用 Boos Helper 采集职位并写入你的数据库（快速开始）

> 目标：把该扩展当作浏览器端数据采集器，将职位数据发送到你自己的 API，再由后端入库。

## 1. 前置准备

1. 启动扩展开发模式并在浏览器加载。
2. 打开 Boss 直聘职位页面（推荐 `/web/geek/job-recommend` 或 `/web/geek/jobs`）。
3. 确保页面左上角 `Helper` 面板已经正常出现。

## 2. 控制台一键采集

在页面控制台执行：

```js
await window.__bh_exportJobsToApi({
  endpoint: 'https://your-api.example.com/crawl/boss/jobs',
  token: 'your-api-token',
  maxPages: 3,
  includeDetail: true,
  pageDelayMs: 2000,
  dryRun: false,
})
```

### 参数说明

- `endpoint`：你的采集接收接口。
- `token`：可选，Bearer Token。
- `maxPages`：最多采几页，默认 `3`。
- `includeDetail`：是否尝试补全职位详情（会更慢，字段更全）。
- `pageDelayMs`：翻页间隔，默认 `1800ms`。
- `dryRun`：`true` 时只在本地日志输出，不发请求。

## 3. 上报数据结构

每一页会 POST 一个 JSON：

```json
{
  "source": "boss-helper",
  "page": 1,
  "pageSize": 30,
  "hasMore": true,
  "items": [
    {
      "encryptJobId": "...",
      "securityId": "...",
      "lid": "...",
      "jobName": "前端工程师",
      "salaryDesc": "20-35K",
      "cityName": "上海",
      "brandName": "某某科技",
      "postDescription": "...",
      "crawledAt": "2026-01-01T00:00:00.000Z",
      "source": "boss-helper"
    }
  ]
}
```

## 4. 后端入库建议

- 以 `encryptJobId` 做幂等去重主键。
- 额外记录 `crawledAt`（采集时间）与 `source`（来源）。
- 保存原始 JSON 快照（便于后续字段回放和重解析）。

## 5. 风险提示

- 请遵守目标网站服务条款与本地法律法规。
- 建议控制采集频率，避免高并发连续翻页。
- 该能力用于职位数据采集，不建议混用自动投递行为。
