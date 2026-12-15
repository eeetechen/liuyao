import React, { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { RefreshCw, Sparkles, ChevronDown, ChevronUp, Coins, ArrowRight } from 'lucide-react'
import type { CoinMode, Quote } from '../types'

interface HomeStageProps {
  quote: Quote
  onRefreshQuote: () => void
  coinModes: CoinMode[]
  selectedModeId: string
  onSelectMode: (id: string) => void
  baseNotices: string[]
  gender: '男' | '女' | ''
  onSelectGender: (g: '男' | '女') => void
  question: string
  onChangeQuestion: (q: string) => void
  onStart: () => void
}

export const HomeStage: React.FC<HomeStageProps> = ({
  quote,
  onRefreshQuote,
  coinModes,
  selectedModeId,
  onSelectMode,
  baseNotices,
  gender,
  onSelectGender,
  question,
  onChangeQuestion,
  onStart,
}) => {
  const [showAllNotices, setShowAllNotices] = useState(false)
  const activeMode = coinModes.find((m) => m.id === selectedModeId) || coinModes[0]
  const allNotices = activeMode ? [activeMode.noticeTip, ...baseNotices] : baseNotices

  return (
    <motion.div
      initial={{ opacity: 0, y: 18 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -18 }}
      transition={{ duration: 0.45 }}
      className="relative mx-auto max-w-4xl px-4 py-8 sm:py-12"
    >
      {/* Ambient Astrolabe Bagua Emblem */}
      <div className="pointer-events-none absolute -top-12 left-1/2 -z-10 h-72 w-72 -translate-x-1/2 opacity-20 sm:h-96 sm:w-96">
        <svg viewBox="0 0 300 300" className="h-full w-full animate-spin-slow">
          <defs>
            <linearGradient id="baguaGold" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stopColor="#fde6a8" />
              <stop offset="100%" stopColor="#a66f21" />
            </linearGradient>
          </defs>
          <circle cx="150" cy="150" r="140" fill="none" stroke="url(#baguaGold)" strokeWidth="1" strokeDasharray="4 6" />
          <circle cx="150" cy="150" r="112" fill="none" stroke="url(#baguaGold)" strokeWidth="1.2" opacity="0.7" />
          <circle cx="150" cy="150" r="68" fill="none" stroke="url(#baguaGold)" strokeWidth="0.8" strokeDasharray="2 4" />
          {['☰', '☱', '☲', '☳', '☴', '☵', '☶', '☷'].map((sym, idx) => {
            const angle = (idx * 45 - 90) * (Math.PI / 180)
            const x = 150 + Math.cos(angle) * 126
            const y = 150 + Math.sin(angle) * 126
            return (
              <text
                key={sym}
                x={x}
                y={y}
                textAnchor="middle"
                dominantBaseline="central"
                fill="#e9bd67"
                fontSize="18"
              >
                {sym}
              </text>
            )
          })}
        </svg>
      </div>

      {/* Header */}
      <div className="mb-8 text-center">
        <motion.div
          initial={{ opacity: 0, scale: 0.92 }}
          animate={{ opacity: 1, scale: 1 }}
          className="mb-3 inline-flex items-center gap-2 rounded-full border border-amber-400/25 bg-amber-500/10 px-4 py-1 text-xs tracking-[0.22em] text-amber-200/90"
        >
          <Sparkles className="h-3.5 w-3.5 text-amber-300" />
          玄枢六爻 · 灵境纳甲排盘
        </motion.div>
        <h1 className="font-serif-cn gold-text text-3xl font-bold tracking-wider sm:text-5xl">
          问卦观象 · 洞见天机
        </h1>
      </div>

      {/* Daily Hitokoto Card */}
      <div className="glass-panel relative mb-6 overflow-hidden rounded-2xl p-6 sm:p-8">
        <div className="mb-2 flex items-center justify-between text-xs text-amber-300/70">
          <span className="inline-flex items-center gap-1.5 tracking-widest">
            <span className="h-1.5 w-1.5 rounded-full bg-amber-400" />
            每日一言 · {quote.tag}
          </span>
          <button
            type="button"
            onClick={onRefreshQuote}
            className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-amber-400/20 px-2.5 py-1 text-amber-200/80 transition hover:border-amber-400/50 hover:bg-amber-400/10 hover:text-amber-100"
          >
            <RefreshCw className="h-3 w-3" />
            换一句
          </button>
        </div>

        <AnimatePresence mode="wait">
          <motion.div
            key={quote.text}
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -8 }}
            transition={{ duration: 0.35 }}
            className="py-3 text-center"
          >
            <p className="font-serif-cn text-lg leading-relaxed tracking-wide text-amber-50 sm:text-2xl">
              「 {quote.text} 」
            </p>
            <p className="mt-3 text-right text-xs tracking-widest text-amber-300/65 sm:text-sm">
              —— {quote.source}
            </p>
          </motion.div>
        </AnimatePresence>

        {/* Auto-scrolling Notices Strip */}
        <div className="mt-4 border-t border-amber-400/15 pt-4">
          <div className="mb-2 flex items-center justify-between text-[11px] text-slate-400">
            <span className="tracking-wider text-amber-300/80">起卦注意事项（悬停可暂停）</span>
            <button
              type="button"
              onClick={() => setShowAllNotices((v) => !v)}
              className="inline-flex cursor-pointer items-center gap-1 text-amber-300/70 transition hover:text-amber-200"
            >
              {showAllNotices ? (
                <>
                  收起列表 <ChevronUp className="h-3 w-3" />
                </>
              ) : (
                <>
                  查看全部 ({allNotices.length}) <ChevronDown className="h-3 w-3" />
                </>
              )}
            </button>
          </div>

          {!showAllNotices ? (
            <div className="relative overflow-hidden rounded-lg bg-black/30 py-2">
              <div className="pointer-events-none absolute inset-y-0 left-0 z-10 w-10 bg-gradient-to-r from-[#0a0d18] to-transparent" />
              <div className="pointer-events-none absolute inset-y-0 right-0 z-10 w-10 bg-gradient-to-l from-[#0a0d18] to-transparent" />
              <div className="animate-marquee text-xs text-slate-300/90">
                {[...allNotices, ...allNotices].map((tip, idx) => (
                  <span key={idx} className="mx-6 inline-flex items-center gap-2 whitespace-nowrap">
                    <span className="text-amber-400/80">◆</span>
                    <span>{tip}</span>
                  </span>
                ))}
              </div>
            </div>
          ) : (
            <motion.ul
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: 'auto' }}
              className="space-y-1.5 rounded-lg bg-black/30 p-3 text-xs leading-relaxed text-slate-300"
            >
              {allNotices.map((tip, idx) => (
                <li key={idx} className="flex items-start gap-2">
                  <span className="mt-0.5 text-amber-400">{idx + 1}.</span>
                  <span className={idx === 0 ? 'text-amber-200' : ''}>{tip}</span>
                </li>
              ))}
            </motion.ul>
          )}
        </div>
      </div>

      {/* Setup Card: Coin Mode + Gender + Question */}
      <div className="glass-panel rounded-2xl p-6 sm:p-7">
        {/* Coin Mode Selector (Synced with Notices & Next Screen) */}
        <div className="mb-6">
          <div className="mb-2.5 flex items-center justify-between">
            <label className="flex items-center gap-2 text-sm font-medium text-amber-100">
              <Coins className="h-4 w-4 text-amber-400" />
              选择硬币/铜钱标记方式（与后续选爻严格对应）
            </label>
          </div>
          <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
            {coinModes.map((mode) => {
              const active = mode.id === selectedModeId
              return (
                <button
                  key={mode.id}
                  type="button"
                  onClick={() => onSelectMode(mode.id)}
                  className={`cursor-pointer rounded-xl border p-3 text-left transition ${
                    active
                      ? 'border-amber-400/80 bg-amber-500/15 shadow-[0_0_20px_rgba(217,169,78,0.18)]'
                      : 'border-white/10 bg-white/[0.03] hover:border-amber-400/35 hover:bg-white/[0.06]'
                  }`}
                >
                  <div className="text-sm font-semibold text-amber-50">{mode.name}</div>
                  <div className="mt-1 text-[11px] text-amber-200/75">
                    老阳：{mode.options[0]?.pattern}
                  </div>
                  <div className="text-[11px] text-slate-400">
                    老阴：{mode.options[3]?.pattern}
                  </div>
                </button>
              )
            })}
          </div>
          {activeMode && (
            <p className="mt-2 text-xs text-amber-300/75">{activeMode.ruleTip}</p>
          )}
        </div>

        {/* Gender Selection */}
        <div className="mb-6">
          <label className="mb-2.5 block text-sm font-medium text-amber-100">
            选择求测人性别 <span className="text-xs font-normal text-amber-300/60">（必选，影响感情用神提示与小人形象）</span>
          </label>
          <div className="grid grid-cols-2 gap-3">
            {(['男', '女'] as const).map((g) => {
              const selected = gender === g
              return (
                <button
                  key={g}
                  type="button"
                  onClick={() => onSelectGender(g)}
                  className={`group flex cursor-pointer items-center justify-center gap-3 rounded-xl border py-3.5 text-base font-medium transition ${
                    selected
                      ? g === '男'
                        ? 'border-sky-400/80 bg-sky-500/15 text-sky-100 shadow-[0_0_22px_rgba(56,189,248,0.2)]'
                        : 'border-rose-400/80 bg-rose-500/15 text-rose-100 shadow-[0_0_22px_rgba(251,113,133,0.2)]'
                      : 'border-white/10 bg-white/[0.03] text-slate-300 hover:border-amber-400/40 hover:bg-white/[0.06]'
                  }`}
                >
                  <span
                    className={`flex h-7 w-7 items-center justify-center rounded-full text-sm font-bold ${
                      g === '男' ? 'bg-sky-400/20 text-sky-300' : 'bg-rose-400/20 text-rose-300'
                    }`}
                  >
                    {g === '男' ? '乾' : '坤'}
                  </span>
                  <span>{g === '男' ? '男 · 乾造' : '女 · 坤造'}</span>
                </button>
              )
            })}
          </div>
        </div>

        {/* Optional Question */}
        <div className="mb-6">
          <label className="mb-2 block text-sm font-medium text-amber-100">
            默念所问之事 <span className="text-xs font-normal text-slate-400">（选填，将自动带入 DeepSeek 问卦提示词）</span>
          </label>
          <input
            type="text"
            value={question}
            onChange={(e) => onChangeQuestion(e.target.value)}
            placeholder="例如：近期申请的新岗位能否拿到 Offer？"
            maxLength={120}
            className="w-full rounded-xl border border-white/15 bg-black/35 px-4 py-3 text-sm text-amber-50 placeholder-slate-500 outline-none transition focus:border-amber-400/70 focus:ring-2 focus:ring-amber-400/20"
          />
        </div>

        {/* CTA */}
        <div className="flex flex-col items-center">
          <button
            type="button"
            disabled={!gender}
            onClick={onStart}
            className="gold-btn flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl px-8 py-4 text-base font-bold tracking-widest text-[#150f05] transition disabled:cursor-not-allowed disabled:opacity-40 sm:w-auto sm:min-w-[260px]"
          >
            <span>{gender ? '心静意诚 · 开始起卦' : '请先选择性别'}</span>
            <ArrowRight className="h-4 w-4" />
          </button>
        </div>
      </div>
    </motion.div>
  )
}
