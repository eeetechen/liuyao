import React, { useEffect, useState } from 'react'
import { AnimatePresence, motion } from 'framer-motion'
import { X, Copy, Check } from 'lucide-react'
import type { AnalysisResult, ConfigResponse, DivineResponse, Quote } from './types'
import { HomeStage } from './components/HomeStage'
import { ManualCastStage } from './components/ManualCastStage'
import { PaipanAnimationStage } from './components/PaipanAnimationStage'
import { ChartOverviewStage } from './components/ChartOverviewStage'
import { AnalysisTheatreStage } from './components/AnalysisTheatreStage'
import { copyTextRobust } from './utils/clipboard'

type AppStage = 'home' | 'manual' | 'paipan' | 'chart' | 'theatre'

export default function App() {
  const [config, setConfig] = useState<ConfigResponse | null>(null)
  const [quote, setQuote] = useState<Quote>({
    text: '天行健，君子以自强不息；地势坤，君子以厚德载物。',
    source: '《周易·乾坤》',
    tag: '乾坤',
  })
  const [stage, setStage] = useState<AppStage>('home')
  const [selectedModeId, setSelectedModeId] = useState('ab')
  const [gender, setGender] = useState<'男' | '女' | ''>('')
  const [question, setQuestion] = useState('')
  const [lines, setLines] = useState<(number | null)[]>([null, null, null, null, null, null])

  const [divineData, setDivineData] = useState<DivineResponse | null>(null)
  const [selectedLiuQin, setSelectedLiuQin] = useState('')
  const [analysisData, setAnalysisData] = useState<AnalysisResult | null>(null)

  const [loadingDivine, setLoadingDivine] = useState(false)
  const [loadingAnalyze, setLoadingAnalyze] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  const [toast, setToast] = useState<string | null>(null)
  const [fallbackPrompt, setFallbackPrompt] = useState<string | null>(null)
  const [copiedModal, setCopiedModal] = useState(false)

  useEffect(() => {
    fetch('/api/config')
      .then((res) => {
        if (!res.ok) throw new Error('无法连接后端排盘服务')
        return res.json() as Promise<ConfigResponse>
      })
      .then((data) => {
        setConfig(data)
        setQuote(data.dailyQuote)
        if (data.coinModes.length > 0) {
          setSelectedModeId(data.coinModes[0].id)
        }
      })
      .catch((err) => {
        setErrorMsg(err.message || '初始化配置失败')
      })
  }, [])

  const showNotice = (msg: string, fallbackCopyText?: string) => {
    setToast(msg)
    if (fallbackCopyText) {
      setFallbackPrompt(fallbackCopyText)
      setCopiedModal(false)
    }
    setTimeout(() => {
      setToast((prev) => (prev === msg ? null : prev))
    }, 4500)
  }

  const handleRefreshQuote = async () => {
    try {
      const res = await fetch(`/api/quote?current=${encodeURIComponent(quote.text)}`)
      if (res.ok) {
        const q = (await res.json()) as Quote
        setQuote(q)
      }
    } catch {
      // ignore transient errors
    }
  }

  const handleSelectLine = (index: number, code: number) => {
    setLines((prev) => {
      const next = [...prev]
      next[index] = code
      return next
    })
  }

  const handleResetLines = () => {
    setLines([null, null, null, null, null, null])
  }

  const handleSubmitDivine = async () => {
    if (lines.some((v) => v === null) || !gender) return
    setLoadingDivine(true)
    setErrorMsg(null)
    try {
      const res = await fetch('/api/divine', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          lines: lines as number[],
          gender,
          question,
        }),
      })
      const data = await res.json()
      if (!res.ok) {
        throw new Error(data.error || '排盘失败')
      }
      setDivineData(data as DivineResponse)
      setSelectedLiuQin('')
      setAnalysisData(null)
      setStage('paipan')
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : '排盘请求异常')
    } finally {
      setLoadingDivine(false)
    }
  }

  const handleStartAnalysis = async () => {
    if (!divineData || !selectedLiuQin) return
    setLoadingAnalyze(true)
    setErrorMsg(null)
    try {
      const res = await fetch('/api/analyze', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          lines: divineData.chart.lines.map((l) => l.code),
          timestamp: divineData.chart.dateInfo.timestamp,
          gender: divineData.chart.gender,
          question: divineData.chart.question,
          targetLiuQin: selectedLiuQin,
        }),
      })
      const data = await res.json()
      if (!res.ok) {
        throw new Error(data.error || '断卦分析失败')
      }
      setAnalysisData(data as AnalysisResult)
      setStage('theatre')
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : '断卦请求异常')
    } finally {
      setLoadingAnalyze(false)
    }
  }

  const handleRecast = () => {
    setLines([null, null, null, null, null, null])
    setDivineData(null)
    setSelectedLiuQin('')
    setAnalysisData(null)
    setStage('home')
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  const activeCoinMode =
    config?.coinModes.find((m) => m.id === selectedModeId) || config?.coinModes[0]

  return (
    <div className="relative min-h-screen pb-14">
      {/* Global Error Banner */}
      {errorMsg && (
        <div className="mx-auto max-w-4xl px-4 pt-4">
          <div className="flex items-center justify-between rounded-xl border border-rose-500/50 bg-rose-500/15 px-4 py-3 text-xs text-rose-100">
            <span>{errorMsg}</span>
            <button type="button" onClick={() => setErrorMsg(null)} className="cursor-pointer">
              <X className="h-4 w-4" />
            </button>
          </div>
        </div>
      )}

      {/* Main Stage Router */}
      {!config ? (
        <div className="flex min-h-[70vh] flex-col items-center justify-center gap-3 text-amber-200/80">
          <div className="h-10 w-10 animate-spin rounded-full border-2 border-amber-400/30 border-t-amber-300" />
          <span className="text-sm tracking-widest">正在校准东八区干支历...</span>
        </div>
      ) : (
        <AnimatePresence mode="wait">
          {stage === 'home' && (
            <HomeStage
              key="home"
              quote={quote}
              onRefreshQuote={handleRefreshQuote}
              coinModes={config.coinModes}
              selectedModeId={selectedModeId}
              onSelectMode={setSelectedModeId}
              baseNotices={config.baseNotices}
              gender={gender}
              onSelectGender={setGender}
              question={question}
              onChangeQuestion={setQuestion}
              onStart={() => {
                setStage('manual')
                window.scrollTo({ top: 0, behavior: 'smooth' })
              }}
            />
          )}

          {stage === 'manual' && activeCoinMode && (
            <ManualCastStage
              key="manual"
              coinMode={activeCoinMode}
              coinModes={config.coinModes}
              onChangeMode={setSelectedModeId}
              lines={lines}
              onSelectLine={handleSelectLine}
              onResetLines={handleResetLines}
              onBack={() => setStage('home')}
              onSubmitDivine={handleSubmitDivine}
              loading={loadingDivine}
            />
          )}

          {stage === 'paipan' && divineData && (
            <PaipanAnimationStage
              key="paipan"
              chart={divineData.chart}
              onComplete={() => {
                setStage('chart')
                window.scrollTo({ top: 0, behavior: 'smooth' })
              }}
            />
          )}

          {stage === 'chart' && divineData && (
            <ChartOverviewStage
              key="chart"
              chart={divineData.chart}
              relations={divineData.relations}
              askLiuQinPrompt={divineData.askLiuQinPrompt}
              liuQinOptions={config.liuQinOptions}
              selectedLiuQin={selectedLiuQin}
              onSelectLiuQin={setSelectedLiuQin}
              onStartAnalysis={handleStartAnalysis}
              analyzing={loadingAnalyze}
              onRecast={handleRecast}
              onReplayPaipan={() => setStage('paipan')}
              onNotify={showNotice}
            />
          )}

          {stage === 'theatre' && divineData && analysisData && (
            <AnalysisTheatreStage
              key="theatre"
              chart={divineData.chart}
              analysis={analysisData}
              onBackToChart={() => {
                setStage('chart')
                window.scrollTo({ top: 0, behavior: 'smooth' })
              }}
              onRecast={handleRecast}
              onNotify={showNotice}
            />
          )}
        </AnimatePresence>
      )}

      {/* Toast Notification */}
      <AnimatePresence>
        {toast && (
          <motion.div
            initial={{ opacity: 0, y: 24 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 24 }}
            className="fixed bottom-6 left-1/2 z-50 w-[92vw] max-w-lg -translate-x-1/2 rounded-2xl border border-amber-400/50 bg-[#121626]/95 px-5 py-3.5 text-center text-xs font-medium text-amber-100 shadow-2xl backdrop-blur-md"
          >
            {toast}
          </motion.div>
        )}
      </AnimatePresence>

      {/* Fallback Manual Copy Modal (for restricted HTTP LAN contexts) */}
      <AnimatePresence>
        {fallbackPrompt && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-sm"
          >
            <div className="glass-panel w-full max-w-2xl rounded-2xl p-5">
              <div className="mb-3 flex items-center justify-between">
                <h4 className="text-sm font-bold text-amber-100">DeepSeek 提问提示词（手动复制）</h4>
                <button
                  type="button"
                  onClick={() => setFallbackPrompt(null)}
                  className="cursor-pointer rounded-lg p-1 text-slate-400 hover:bg-white/10 hover:text-white"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
              <textarea
                readOnly
                value={fallbackPrompt}
                rows={10}
                onFocus={(e) => e.currentTarget.select()}
                className="w-full rounded-xl border border-white/15 bg-black/50 p-3 font-mono text-xs text-slate-200 outline-none"
              />
              <div className="mt-3 flex justify-end gap-2">
                <button
                  type="button"
                  onClick={async () => {
                    const ok = await copyTextRobust(fallbackPrompt)
                    if (ok) setCopiedModal(true)
                  }}
                  className="gold-btn inline-flex cursor-pointer items-center gap-1.5 rounded-xl px-4 py-2 text-xs font-bold text-[#150f05]"
                >
                  {copiedModal ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                  {copiedModal ? '已复制' : '复制全文'}
                </button>
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  )
}
