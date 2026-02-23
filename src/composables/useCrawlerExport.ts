import type { MyJobListData } from '@/stores/jobs'
import { usePager } from '@/pages/zhipin/hooks/usePager'
import { jobList } from '@/stores/jobs'
import { delay } from '@/utils'
import { logger } from '@/utils/logger'
import { request } from '@/utils/request'

export interface ExportJobItem {
  encryptJobId: string
  securityId: string
  lid: string
  jobName?: string
  salaryDesc?: string
  cityName?: string
  areaDistrict?: string
  brandName?: string
  brandScaleName?: string
  brandIndustry?: string
  experienceName?: string
  degreeName?: string
  labels?: string[]
  bossName?: string
  bossTitle?: string
  activeTimeDesc?: string
  postDescription?: string
  address?: string
  crawledAt: string
  source: 'boss-helper'
}

export interface ExportPayload {
  source: 'boss-helper'
  page: number
  pageSize: number
  hasMore: boolean
  items: ExportJobItem[]
}

export interface ExportToApiOptions {
  endpoint: string
  token?: string
  maxPages?: number
  includeDetail?: boolean
  pageDelayMs?: number
  dryRun?: boolean
}

function toExportItem(item: MyJobListData): ExportJobItem {
  const card = item.card
  return {
    encryptJobId: item.encryptJobId,
    securityId: item.securityId,
    lid: item.lid,
    jobName: card?.jobName ?? item.jobName,
    salaryDesc: card?.salaryDesc ?? item.salaryDesc,
    cityName: card?.cityName ?? item.cityName,
    areaDistrict: item.areaDistrict,
    brandName: card?.brandName ?? item.brandName,
    brandScaleName: item.brandScaleName,
    brandIndustry: item.brandIndustry,
    experienceName: card?.experienceName ?? item.experienceName,
    degreeName: card?.degreeName ?? item.degreeName,
    labels: card?.jobLabels ?? item.skills,
    bossName: card?.bossName ?? item.bossName,
    bossTitle: card?.bossTitle,
    activeTimeDesc: card?.activeTimeDesc ?? item.activeTimeDesc,
    postDescription: card?.postDescription,
    address: card?.address,
    crawledAt: new Date().toISOString(),
    source: 'boss-helper',
  }
}

async function upload(payload: ExportPayload, options: ExportToApiOptions) {
  if (options.dryRun) {
    logger.info('职位采集 dry-run', payload)
    return
  }

  await request.post({
    url: options.endpoint,
    headers: {
      'Content-Type': 'application/json',
      ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}),
    },
    data: JSON.stringify(payload),
    timeout: 30,
    responseType: 'json',
    isBackground: true,
  })
}

export async function exportJobsToApi(options: ExportToApiOptions) {
  const maxPages = Math.max(1, options.maxPages ?? 3)
  const includeDetail = options.includeDetail ?? false
  const pageDelayMs = Math.max(800, options.pageDelayMs ?? 1800)
  const { page, next } = usePager()

  let handled = 0
  while (handled < maxPages) {
    if (includeDetail) {
      for (const item of jobList.list) {
        try {
          if (!item.card) {
            await item.getCard()
          }
        }
        catch (e) {
          logger.warn('职位详情拉取失败，降级使用列表数据', item.encryptJobId, e)
        }
      }
    }

    const payload: ExportPayload = {
      source: 'boss-helper',
      page: page.value.page,
      pageSize: page.value.pageSize,
      hasMore: page.value.page < 10,
      items: jobList.list.map(toExportItem),
    }

    await upload(payload, options)
    handled++

    if (handled >= maxPages) {
      break
    }

    const canNext = next()
    if (!canNext) {
      break
    }
    await delay(pageDelayMs)
  }

  logger.info('职位采集完成', { handled, maxPages, endpoint: options.endpoint })
  return { handled }
}
