import React from 'react'
import { motion } from 'framer-motion'
import { ArrowLeft, Compass, RotateCcw, CheckCircle2 } from 'lucide-react'
import type { CoinMode } from '../types'

interface ManualCastStageProps {
  coinMode: CoinMode
  coinModes: CoinMode[]
  onChangeMode: (id: string) => void
  lines: (number | null)[] // index 0 = 初爻 .. index 5 = 上爻
  onSelectLine: (index: number, code: number) => void
  onResetLines: () => void
  onBack: () => void
  onSubmitDivine: () => void
  loading: boolean
}

const POS_NAMES = ['初爻（第1次摇币）', '二爻（第2次摇币）', '三爻（第3次摇币）', '四爻（第4次摇币）', '五爻（第5次摇币）', '上爻（第6次摇币）']

export const ManualCastStage: React.FC<ManualCastStageProps> = ({
  coinMode,
  coinModes,
  onChangeMode,
  lines,
  onSelectLine,
  onResetLines,
  onBack,
  onSubmitDivine,
  loading,
}) => {
  // Determine which line is currently next to fill (bottom-up: 0 -> 5)
  const nextEmptyIdx = lines.findIndex((v) => v === null)
  const completedCount = lines.filter((v) => v !== null).length
  const allFilled = completedCount === 6

  // Display top-to-bottom visually (5 down to 0) as standard hexagram layout, while highlighting bottom-up order
  const displayOrder = [5, 4, 3, 2, 1, 0]

  return (
    <motion.div
      initial={{ opacity: 0, y: 18 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -18 }}
      transition={{ duration: 0.4 }}
      className="mx-auto max-w-5xl px-3 pt-4 pb-28 sm:px-4 sm:py-8 lg:pb-10"
    >
      {/* Top Bar */}
      <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
        <button
          type="button"
          onClick={onBack}
          className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-white/10 bg-white/5 px-3.5 py-2 text-xs text-slate-300 transition hover:border-amber-400/40 hover:text-amber-100"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          返回首页
        </button>

        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs text-slate-400">切换标记方式：</span>
          {coinModes.map((m) => (
            <button
              key={m.id}
              type="button"
              onClick={() => onChangeMode(m.id)}
              className={`cursor-pointer rounded-lg px-2.5 py-1 text-xs transition ${
                m.id === coinMode.id
                  ? 'border border-amber-400/70 bg-amber-500/20 text-amber-100'
                  : 'border border-white/10 bg-white/5 text-slate-400 hover:text-slate-200'
              }`}
            >
              {m.name}
            </button>
          ))}
        </div>
      </div>

      {/* Synced Rule Banner */}
      <div className="glass-panel mb-6 rounded-2xl p-4 sm:p-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="font-serif-cn gold-text text-xl font-bold sm:text-2xl">
              手动录入六爻（自下而上）
            </h2>
            <p className="mt-1 text-xs text-amber-200/80 sm:text-sm">
              {coinMode.ruleTip}。请用手中三枚硬币/铜钱依次摇六次，从最底下的「初爻」往上点选。
            </p>
          </div>
          <div className="flex items-center gap-2">
            <span className="rounded-lg border border-amber-400/25 bg-amber-500/10 px-3 py-1.5 text-xs font-semibold text-amber-200">
              已完成 {completedCount} / 6 爻
            </span>
            {completedCount > 0 && (
              <button
                type="button"
                onClick={onResetLines}
                className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-white/10 bg-white/5 px-2.5 py-1.5 text-xs text-slate-300 transition hover:border-rose-400/50 hover:text-rose-200"
              >
                <RotateCcw className="h-3.5 w-3.5" />
                重选
              </button>
            )}
          </div>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-[1fr_260px]">
        {/* Six Yao Selector Rows */}
        <div className="space-y-3">
          {displayOrder.map((idx) => {
            const val = lines[idx]
            const isCurrent = idx === nextEmptyIdx
            const isFilled = val !== null

            return (
              <motion.div
                key={idx}
                layout
                className={`rounded-2xl border p-3.5 transition sm:p-4 ${
                  isCurrent
                    ? 'border-amber-400/80 bg-amber-500/[0.09] shadow-[0_0_26px_rgba(217,169,78,0.16)]'
                    : isFilled
                      ? 'border-emerald-400/30 bg-white/[0.04]'
                      : 'border-white/10 bg-white/[0.02] opacity-80'
                }`}
              >
                <div className="mb-2.5 flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span
                      className={`inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ${
                        isFilled
                          ? 'bg-emerald-500/20 text-emerald-300'
                          : isCurrent
                            ? 'bg-amber-400 text-[#150f05]'
                            : 'bg-white/10 text-slate-400'
                      }`}
                    >
                      {idx + 1}
                    </span>
                    <span className="text-sm font-semibold text-amber-50">{POS_NAMES[idx]}</span>
                    {isCurrent && (
                      <span className="animate-pulse rounded-full bg-amber-400/20 px-2 py-0.5 text-[11px] text-amber-300">
                        请录入此爻
                      </span>
                    )}
                  </div>
                  {isFilled && (
                    <span className="inline-flex items-center gap-1 text-xs text-emerald-300">
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      已选：{coinMode.options.find((o) => o.code === val)?.yaoName} (
                      {coinMode.options.find((o) => o.code === val)?.pattern})
                    </span>
                  )}
                </div>

                <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                  {coinMode.options.map((opt) => {
                    const chosen = val === opt.code
                    return (
                      <button
                        key={opt.code}
                        type="button"
                        onClick={() => onSelectLine(idx, opt.code)}
                        className={`group flex cursor-pointer flex-col items-center rounded-xl border px-2 py-2.5 text-center transition ${
                          chosen
                            ? opt.isMoving
                              ? 'border-amber-400 bg-amber-500/25 shadow-[0_0_16px_rgba(245,158,11,0.3)]'
                              : 'border-sky-400/80 bg-sky-500/20 shadow-[0_0_14px_rgba(56,189,248,0.22)]'
                            : 'border-white/10 bg-black/30 hover:border-amber-400/45 hover:bg-white/[0.06]'
                        }`}
                      >
                        {/* 3 Coin Icons */}
                        <div className="mb-1.5 flex items-center gap-1">
                          {opt.coins.map((face, cIdx) => {
                            const isYangCoin = face === coinMode.yangFace
                            return (
                              <span
                                key={cIdx}
                                className={`flex h-6 w-6 items-center justify-center rounded-full border text-[11px] font-bold ${
                                  isYangCoin
                                    ? 'border-amber-300/80 bg-amber-400/25 text-amber-100'
                                    : 'border-slate-500/70 bg-slate-700/50 text-slate-300'
                                }`}
                              >
                                {face}
                              </span>
                            )
                          })}
                        </div>
                        <div className="flex items-center gap-1 text-sm font-bold text-amber-50">
                          <span>{opt.yaoName}</span>
                          <span className="text-xs font-mono text-amber-300">{opt.pattern}</span>
                        </div>
                        <div className="mt-0.5 text-[10px] text-slate-400">{opt.shortDesc}</div>
                      </button>
                    )
                  })}
                </div>
              </motion.div>
            )
          })}
        </div>

        {/* Right Live Preview & Submit (Desktop) */}
        <div className="hidden lg:sticky lg:top-6 lg:block lg:self-start">
          <div className="glass-panel rounded-2xl p-5">
            <h3 className="mb-3 text-center text-sm font-semibold tracking-wider text-amber-200">
              实时卦象预览
            </h3>

            {/* Hexagram Bars Preview */}
            <div className="mb-4 flex flex-col gap-2.5 rounded-xl bg-black/40 p-4">
              {displayOrder.map((idx) => {
                const code = lines[idx]
                const isYang = code === 7 || code === 9
                const isMoving = code === 6 || code === 9
                return (
                  <div key={idx} className="flex items-center gap-2.5">
                    <span className="w-5 text-right text-[10px] text-slate-500">{idx + 1}</span>
                    <div className="flex h-4 flex-1 items-center justify-center">
                      {code === null ? (
                        <div className="h-1.5 w-full rounded-full border border-dashed border-white/15" />
                      ) : isYang ? (
                        <motion.div
                          initial={{ scaleX: 0 }}
                          animate={{ scaleX: 1 }}
                          className={`h-2.5 w-full rounded-sm ${
                            isMoving
                              ? 'bg-gradient-to-r from-amber-300 via-amber-400 to-rose-400 shadow-[0_0_10px_rgba(245,158,11,0.5)]'
                              : 'bg-amber-200/85'
                          }`}
                        />
                      ) : (
                        <motion.div
                          initial={{ scaleX: 0 }}
                          animate={{ scaleX: 1 }}
                          className="flex w-full items-center justify-between gap-3"
                        >
                          <div
                            className={`h-2.5 flex-1 rounded-sm ${
                              isMoving
                                ? 'bg-gradient-to-r from-rose-400 to-amber-300 shadow-[0_0_10px_rgba(251,113,133,0.45)]'
                                : 'bg-sky-200/75'
                            }`}
                          />
                          <div
                            className={`h-2.5 flex-1 rounded-sm ${
                              isMoving
                                ? 'bg-gradient-to-r from-amber-300 to-rose-400 shadow-[0_0_10px_rgba(251,113,133,0.45)]'
                                : 'bg-sky-200/75'
                            }`}
                          />
                        </motion.div>
                      )}
                    </div>
                    <span className="w-4 text-center text-xs font-bold text-amber-300">
                      {code === 9 ? '○' : code === 6 ? '×' : ''}
                    </span>
                  </div>
                )
              })}
            </div>

            <div className="mb-4 rounded-xl border border-amber-400/15 bg-amber-500/5 p-3 text-[11px] leading-relaxed text-slate-300">
              点击排盘后，系统将自动取当前<span className="text-amber-200">东八区（UTC+8）</span>精确节气干支时间起卦，演绎八卦流转并定位世应。
            </div>

            <button
              type="button"
              disabled={!allFilled || loading}
              onClick={onSubmitDivine}
              className="gold-btn flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl py-3.5 text-sm font-bold tracking-widest text-[#150f05] transition disabled:cursor-not-allowed disabled:opacity-35"
            >
              <Compass className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
              <span>{loading ? '正在起卦排盘...' : allFilled ? '开始排盘' : `还差 ${6 - completedCount} 爻`}</span>
            </button>
          </div>
        </div>
      </div>

      {/* Mobile Sticky Bottom Bar for effortless thumb submission */}
      <div className="fixed inset-x-0 bottom-0 z-30 border-t border-amber-400/25 bg-[#090c17]/95 px-4 py-3 backdrop-blur-lg lg:hidden">
        <div className="mx-auto flex max-w-lg items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <div className="flex flex-col gap-0.5">
              {displayOrder.map((idx) => {
                const code = lines[idx]
                const isYang = code === 7 || code === 9
                return (
                  <div key={idx} className="flex w-8 items-center gap-0.5">
                    {code === null ? (
                      <div className="h-1 w-full rounded-full bg-white/15" />
                    ) : isYang ? (
                      <div className="h-1 w-full rounded-full bg-amber-300" />
                    ) : (
                      <>
                        <div className="h-1 flex-1 rounded-full bg-sky-300" />
                        <div className="h-1 flex-1 rounded-full bg-sky-300" />
                      </>
                    )}
                  </div>
                )
              })}
            </div>
            <div className="text-xs">
              <div className="font-bold text-amber-200">{completedCount} / 6 爻</div>
              <div className="text-[10px] text-slate-400">东八区实时起卦</div>
            </div>
          </div>

          <button
            type="button"
            disabled={!allFilled || loading}
            onClick={onSubmitDivine}
            className="gold-btn flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-xl py-3 text-sm font-bold tracking-wider text-[#150f05] disabled:cursor-not-allowed disabled:opacity-35"
          >
            <Compass className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
            <span>{loading ? '排盘中...' : allFilled ? '开始排盘' : `还差 ${6 - completedCount} 爻`}</span>
          </button>
        </div>
      </div>
    </motion.div>
  )
}
