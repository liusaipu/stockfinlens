import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { PythonDepsModal } from './PythonDepsModal'

// Mock Wails 生成的 API 与运行时，避免组件测试依赖真实后端
vi.mock('./api', () => ({
  CheckPythonDependencies: vi.fn(),
  InstallPythonDependencies: vi.fn(),
  MarkPythonDepsChecked: vi.fn(),
}))

vi.mock('../wailsjs/runtime', () => ({
  EventsOn: vi.fn(),
  EventsOff: vi.fn(),
}))

import {
  CheckPythonDependencies,
  InstallPythonDependencies,
} from './api'

// jsdom 未实现 scrollIntoView，补空实现避免组件 effect 抛错
Element.prototype.scrollIntoView = Element.prototype.scrollIntoView || (() => {})

const mockedCheck = vi.mocked(CheckPythonDependencies)
const mockedInstall = vi.mocked(InstallPythonDependencies)

function envResult(overrides: Record<string, any> = {}) {
  return {
    pythonFound: true,
    pythonPath: '/usr/bin/python3',
    version: 'Python 3.12.1',
    runnable: true,
    isStorePython: false,
    meetsRequirement: true,
    minPythonVersion: '3.10',
    packages: [
      { name: 'onnxruntime', moduleName: 'onnxruntime', display: 'ONNX Runtime', required: true, installed: true, version: '1.17.0' },
      { name: 'numpy', moduleName: 'numpy', display: 'NumPy', required: true, installed: false, version: '' },
    ],
    allReady: false,
    ready: false,
    missing: ['numpy'],
    foundPythons: [],
    ...overrides,
  } as any
}

describe('PythonDepsModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockedInstall.mockResolvedValue(undefined as any)
  })

  it('检测到 Windows Store 版 Python 时给出明确提示且不提供一键安装', async () => {
    mockedCheck.mockResolvedValue(envResult({
      pythonPath: 'C:\\Users\\foo\\AppData\\Local\\Microsoft\\WindowsApps\\python.exe',
      version: '',
      runnable: false,
      isStorePython: true,
      packages: [],
      missing: ['onnxruntime', 'scikit-learn', 'numpy'],
    }))
    render(<PythonDepsModal isOpen={true} onClose={() => {}} />)
    await waitFor(() => {
      // 标题与卸载步骤中均出现该文案，确认至少有一处即可
      expect(screen.getAllByText(/Windows Store 版 Python/).length).toBeGreaterThan(0)
    })
    expect(screen.queryByText('一键安装缺失包')).toBeNull()
    expect(screen.getByText(/exit status 9009/)).toBeTruthy()
  })

  it('Python 版本过低时提示升级且不提供一键安装', async () => {
    mockedCheck.mockResolvedValue(envResult({
      version: 'Python 3.9.18',
      meetsRequirement: false,
    }))
    render(<PythonDepsModal isOpen={true} onClose={() => {}} />)
    await waitFor(() => {
      expect(screen.getByText(/版本过低/)).toBeTruthy()
    })
    expect(screen.queryByText('一键安装缺失包')).toBeNull()
  })

  it('Python 版本过低且检测到多个解释器时列出解释器清单', async () => {
    mockedCheck.mockResolvedValue(envResult({
      pythonPath: '/usr/bin/python3',
      version: 'Python 3.9.6',
      meetsRequirement: false,
      foundPythons: [
        '/usr/bin/python3（Python 3.9.6）',
        '/Library/Frameworks/Python.framework/Versions/3.15/bin/python3（Python 3.15.1）',
      ],
    }))
    render(<PythonDepsModal isOpen={true} onClose={() => {}} />)
    await waitFor(() => {
      expect(screen.getByText(/本机检测到的解释器/)).toBeTruthy()
    })
    expect(screen.getByText(/Python\.framework\/Versions\/3\.15/)).toBeTruthy()
    expect(screen.getByText(/STOCKFINLENS_PYTHON/)).toBeTruthy()
  })

  it('缺少必需包时提供一键安装按钮', async () => {
    mockedCheck.mockResolvedValue(envResult())
    render(<PythonDepsModal isOpen={true} onClose={() => {}} />)
    const btn = await screen.findByText('一键安装缺失包')
    btn.click()
    await waitFor(() => {
      expect(mockedInstall).toHaveBeenCalledWith(['numpy'])
    })
  })

  it('全部依赖就绪时显示开始使用', async () => {
    mockedCheck.mockResolvedValue(envResult({
      packages: [
        { name: 'onnxruntime', moduleName: 'onnxruntime', display: 'ONNX Runtime', required: true, installed: true, version: '1.17.0' },
        { name: 'numpy', moduleName: 'numpy', display: 'NumPy', required: true, installed: true, version: '1.26.0' },
      ],
      allReady: true,
      ready: true,
      missing: [],
    }))
    render(<PythonDepsModal isOpen={true} onClose={() => {}} />)
    await waitFor(() => {
      expect(screen.getByText('开始使用')).toBeTruthy()
    })
  })

  it('未检测到 Python 时显示安装指引', async () => {
    mockedCheck.mockResolvedValue(envResult({
      pythonFound: false,
      pythonPath: '',
      version: '',
      runnable: false,
      packages: [],
      missing: [],
    }))
    render(<PythonDepsModal isOpen={true} onClose={() => {}} />)
    await waitFor(() => {
      expect(screen.getByText(/未检测到 Python 环境/)).toBeTruthy()
    })
  })
})
