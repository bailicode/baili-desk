/**
 * AI 新闻浏览器预览模式样例数据（仅非 Wails 运行时按需动态加载）。
 */
import { t } from '@/i18n'
import type {
  AINewsDailiesResult,
  AINewsDailyResult,
  AINewsHotTopicsResult,
  AINewsItemsResult,
  AINewsListItemsOptions,
  AINewsPeriodListResult,
  AINewsPeriodReportResult,
  AINewsResetProvider,
  AINewsResetsResult,
  AINewsStoryResult,
} from '@/types/ainews'

function previewCacheMeta() {
  const now = new Date().toISOString()
  return {
    fromCache: true,
    stale: false,
    fetchedAt: now,
    expiresAt: now,
    warning: t('ainews.preview.warning'),
  }
}

export function previewAINewsItems(opts: AINewsListItemsOptions = {}): AINewsItemsResult {
  return {
    schemaVersion: 1,
    query: {
      mode: opts.mode ?? 'selected',
      category: opts.category ?? '',
      window: opts.window ?? '7d',
      q: opts.query ?? '',
      by: opts.by ?? 'timeline',
      ordering: opts.by === 'published' ? 'publishedAtDesc' : 'timelineDesc',
    },
    items: [
      {
        id: 'preview-1',
        title: t('ainews.preview.itemTitle'),
        originalTitle: 'AIHOT Public REST API 2.0 Preview Sample',
        summary: t('ainews.preview.itemSummary'),
        source: { name: 'AIHOT' },
        links: { aihot: 'https://aihot.news', original: 'https://aihot.news/agent?tab=api' },
        publishedAt: new Date().toISOString(),
        discoveredAt: new Date().toISOString(),
        category: 'ai-products',
        score: 88,
        selected: true,
        reason: t('ainews.preview.itemReason'),
        attribution: { name: 'AIHOT', url: 'https://aihot.news' },
      },
    ],
    page: { count: 1, hasMore: false, nextCursor: '' },
    cache: previewCacheMeta(),
  }
}

export function previewAINewsHotTopics(): AINewsHotTopicsResult {
  const now = Date.now()
  return {
    schemaVersion: 1,
    count: 5,
    items: [
      {
        rank: 1,
        id: 'preview-hot-1',
        storyPublicId: 'preview-story-1',
        title: t('ainews.preview.hotTitle'),
        source: { name: 'AIHOT' },
        links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' },
        sourceCount: 8,
        signalCount: 32,
        participantCount: 40,
        sourceNames: ['TechCrunch', 'The Verge', 'IT之家'],
        latestAt: new Date(now - 12 * 60_000).toISOString(),
      },
      {
        rank: 2,
        id: 'preview-hot-2',
        storyPublicId: 'preview-story-2',
        title: '开源本地 Agent 编排框架发布 2.0，支持多工具并发沙箱',
        source: { name: 'AIHOT' },
        links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' },
        sourceCount: 6,
        signalCount: 24,
        participantCount: 28,
        sourceNames: ['Hacker News', 'GitHub', '量子位'],
        latestAt: new Date(now - 45 * 60_000).toISOString(),
      },
      {
        rank: 3,
        id: 'preview-hot-3',
        storyPublicId: 'preview-story-3',
        title: '端侧多模态小模型在消费级显卡实现实时语音与视觉理解',
        source: { name: 'AIHOT' },
        links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' },
        sourceCount: 5,
        signalCount: 19,
        participantCount: 22,
        sourceNames: ['Ars Technica', '机器之心'],
        latestAt: new Date(now - 2 * 3600_000).toISOString(),
      },
      {
        rank: 4,
        id: 'preview-hot-4',
        storyPublicId: 'preview-story-4',
        title: '主流代码编辑器统一接入 MCP 协议，扩展生态进入标准阶段',
        source: { name: 'AIHOT' },
        links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' },
        sourceCount: 4,
        signalCount: 15,
        participantCount: 19,
        sourceNames: ['InfoQ', 'V2EX'],
        latestAt: new Date(now - 4 * 3600_000).toISOString(),
      },
      {
        rank: 5,
        id: 'preview-hot-5',
        storyPublicId: 'preview-story-5',
        title: 'AI 编程基准评测新增真实仓库长上下文修复赛道',
        source: { name: 'AIHOT' },
        links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' },
        sourceCount: 4,
        signalCount: 12,
        participantCount: 14,
        sourceNames: ['Papers with Code', '新智元'],
        latestAt: new Date(now - 6 * 3600_000).toISOString(),
      },
    ],
    cache: previewCacheMeta(),
  }
}

export function previewAINewsStory(publicId: string): AINewsStoryResult {
  return {
    schemaVersion: 1,
    story: {
      publicId,
      title: t('ainews.preview.storyTitle'),
      status: 'active',
      sourceCount: 3,
      reportCount: 4,
      firstReportAt: new Date(Date.now() - 86400_000).toISOString(),
      latestAt: new Date().toISOString(),
      latest: t('ainews.preview.storyLatest'),
      digest: t('ainews.preview.storyDigest'),
      digestUpdatedAt: new Date().toISOString(),
      links: { aihot: 'https://aihot.news/hot' },
      reports: [],
      storyline: [],
      related: [],
    },
    cache: previewCacheMeta(),
  }
}

export function previewAINewsDailies(): AINewsDailiesResult {
  return {
    schemaVersion: 1,
    count: 1,
    items: [
      {
        date: new Date().toISOString().slice(0, 10),
        generatedAt: new Date().toISOString(),
        leadTitle: t('ainews.preview.dailyTitle'),
        leadParagraph: t('ainews.preview.dailyListLead'),
        links: { aihot: 'https://aihot.news/daily' },
      },
    ],
    cache: previewCacheMeta(),
  }
}

export function previewAINewsDaily(date = ''): AINewsDailyResult {
  return {
    schemaVersion: 1,
    report: {
      date: date || new Date().toISOString().slice(0, 10),
      generatedAt: new Date().toISOString(),
      windowStart: new Date(Date.now() - 86400_000).toISOString(),
      windowEnd: new Date().toISOString(),
      links: { aihot: 'https://aihot.news/daily' },
      lead: {
        title: t('ainews.preview.dailyTitle'),
        leadParagraph: t('ainews.preview.dailyLead'),
      },
      sections: [],
      flashes: [],
      highlights: [],
    },
    cache: previewCacheMeta(),
  }
}

export function previewAINewsPeriods(kind: 'weekly' | 'monthly'): AINewsPeriodListResult {
  return { kind, schemaVersion: 1, count: 0, items: [], cache: previewCacheMeta() }
}

export function previewAINewsPeriod(kind: 'weekly' | 'monthly', id = ''): AINewsPeriodReportResult {
  return {
    kind,
    schemaVersion: 1,
    report: {
      id: id || 'preview',
      periodStart: '',
      periodEnd: '',
      generatedAt: new Date().toISOString(),
      windowStart: '',
      windowEnd: '',
      links: { aihot: 'https://aihot.news' },
      headline: t('ainews.preview.periodHeadline'),
      overview: t('ainews.preview.periodOverview'),
      sections: [],
    },
    cache: previewCacheMeta(),
  }
}

export function previewAINewsResets(
  provider: AINewsResetProvider,
  recentOnly = true,
): AINewsResetsResult {
  return {
    provider,
    recentOnly,
    schemaVersion: 1,
    timezone: 'Asia/Shanghai',
    today: new Date().toISOString().slice(0, 10),
    checkedAt: new Date().toISOString(),
    historyFrom: new Date(Date.now() - 7 * 86400_000).toISOString(),
    count: 0,
    events: [],
    activities: [],
    monitor: {
      status: 'healthy',
      lastAttemptAt: new Date().toISOString(),
      lastCollectedAt: new Date().toISOString(),
      lastVerifiedAt: new Date().toISOString(),
      heldWindowCount: 0,
      pendingCount: 0,
      reviewCount: 0,
    },
    cache: previewCacheMeta(),
  }
}
