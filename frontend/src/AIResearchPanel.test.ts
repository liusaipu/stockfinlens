import { describe, it, expect, vi } from 'vitest'

// Mock Wails 生成的 API 与运行时，避免导入组件时依赖真实后端
vi.mock('./api', () => ({
  GetAIConfig: vi.fn(),
}))
vi.mock('../wailsjs/go/main/App', () => ({
  ClipboardSetText: vi.fn(),
}))

import { isConfigured } from './AIResearchPanel'
import type { ai_researcher } from '../wailsjs/go/models'

function cfg(overrides: Record<string, any> = {}): ai_researcher.AIConfig {
  return {
    enabled: true,
    llm_api_key: 'sk-test',
    search_api_key: '',
    ...overrides,
  } as ai_researcher.AIConfig
}

describe('AIResearchPanel isConfigured', () => {
  it('null 配置视为未配置', () => {
    expect(isConfigured(null)).toBe(false)
  })

  it('未启用视为未配置', () => {
    expect(isConfigured(cfg({ enabled: false }))).toBe(false)
  })

  it('缺少 LLM Key 视为未配置', () => {
    expect(isConfigured(cfg({ llm_api_key: '' }))).toBe(false)
  })

  it('只有 LLM Key（无搜索 Key）即可用（离线模式）', () => {
    expect(isConfigured(cfg())).toBe(true)
  })

  it('LLM Key + 搜索 Key 也可用（联网模式）', () => {
    expect(isConfigured(cfg({ search_api_key: 'tvly-test' }))).toBe(true)
  })
})
