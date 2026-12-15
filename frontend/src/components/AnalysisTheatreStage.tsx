import React, { useEffect, useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import {
  Play,
  Pause,
  RotateCcw,
  SkipForward,
  ChevronLeft,
  ChevronRight,
  Bot,
  Copy,
  ExternalLink,
  ArrowLeft,
  ChevronDown,
  Clock,
  Sparkles,
  BookOpen,
} from 'lucide-react'
import type { AnalysisResult, DivinationChart } from '../types'
import { ElementFigureSVG } from './ElementFigureSVG'
import { copyAndOpenDeepSeek } from '../utils/clipboard'

interface AnalysisTheatreStageProps {
  chart: DivinationChart
  analysis: AnalysisResult
  onBackToChart: () => void
  onRecast: () => void
  onNotify: (msg: string, fallbackCopyText?: string) => void
}

const ROLE_BADGE_STYLE: Record<string, string> = {
  positive: 'border-emerald-400/60 bg-emerald-500/20 text-emerald-100',
  negative: 'border-rose-400/60 bg-rose-500/20 text-rose-100',
  neutral: 'border-amber-400/50 bg-amber-500/20 text-amber-100',
}

export const AnalysisTheatreStage: React.FC<AnalysisTheatreStageProps> = ({
  chart,
  analysis,
  onBackToChart,
  onRecast,
  onNotify,
}) => {
  const [idx, setIdx] = useState(0)
  // Each step plays in 2 beats: 'reason' (display WHY first!) -> 'effect' (launch chars -> morph into Sun/Moon/Element!)
  const [subPhase, setSubPhase] = useState<'reason' | 'effect'>('reason')
  const [playing, setPlaying] = useState(true)
  const [fast, setFast] = useState(false)

  const total = analysis.timeline.length
  const current = analysis.timeline[Math.min(idx, total - 1)]
  const prev = idx > 0 ? analysis.timeline[idx - 1] : null

  const isFinale = current.act === 'finale' || current.phase === 'finale'
  const isActShi = current.act === 'shi'
  const isActTarget = current.act === 'target'

  useEffect(() => {
    setIdx(0)
    setSubPhase('reason')
    setPlaying(true)
  }, [analysis])

  // Sub-phase beat: show reason first, then fire visual effect
  useEffect(() => {
    if (isFinale || current.phase === 'park') {
      setSubPhase('effect')
      return
    }
    setSubPhase('reason')
    const reasonDuration = fast ? 650 : 1250
    const t = setTimeout(() => setSubPhase('effect'), reasonDuration)
    return () => clearTimeout(t)
  }, [idx, fast, isFinale, current.phase])

  // Auto-advance step timer
  useEffect(() => {
    if (!playing || idx >= total - 1) {
      if (idx >= total - 1) setPlaying(false)
      return
    }
    const baseMs =
      current.phase === 'park'
        ? 1700
        : current.phase === 'assemble'
          ? 3000
          : 3500
    const t = setTimeout(() => {
      setIdx((i) => Math.min(i + 1, total - 1))
    }, fast ? Math.round(baseMs * 0.56) : baseMs)
    return () => clearTimeout(t)
  }, [idx, playing, fast, total, current.phase])

  // During 'reason' sub-phase, show actor BEFORE state; once 'effect' fires, transition to AFTER state!
  const shiState =
    subPhase === 'reason' && prev && current.phase !== 'assemble'
      ? prev.shiAfter
      : current.shiAfter
  const targetState =
    subPhase === 'reason' && prev && current.phase !== 'assemble'
      ? prev.targetAfter
      : current.targetAfter

  const shiHasStarted = true
  const targetHasStarted = isActTarget || isFinale

  const activeSceneForShi =
    subPhase === 'effect' && isActShi && current.phase !== 'assemble' && current.phase !== 'park'
      ? current.sceneKey
      : undefined
  const activeSceneForTarget =
    subPhase === 'effect' && isActTarget && current.phase !== 'assemble' && current.phase !== 'park'
      ? current.sceneKey
      : undefined

  const displayLines = [...chart.lines].reverse()

  const verdictStyle =
    analysis.verdict.tone === 'auspicious'
      ? 'border-amber-400/85 bg-gradient-to-r from-amber-500/25 via-emerald-500/15 to-amber-500/25 text-amber-100 shadow-[0_0_38px_rgba(245,158,11,0.34)]'
      : analysis.verdict.tone === 'ominous'
        ? 'border-rose-400/85 bg-gradient-to-r from-rose-600/25 via-red-950/30 to-rose-600/25 text-rose-100 shadow-[0_0_38px_rgba(244,63,94,0.3)]'
        : 'border-sky-400/75 bg-gradient-to-r from-sky-500/20 via-amber-500/15 to-sky-500/20 text-sky-100 shadow-[0_0_32px_rgba(56,189,248,0.26)]'

  const handleOpenDeepSeekReport = async () => {
    const { copied } = await copyAndOpenDeepSeek(analysis.deepSeekPrompt)
    if (copied) {
      onNotify('完整排盘与断卦复核提示词已复制到剪贴板，正在前往 DeepSeek，粘贴发送即可让 AI 解析并检查对错！')
    } else {
      onNotify('已打开 DeepSeek；当前环境自动复制受限，请手动复制下方提示词。', analysis.deepSeekPrompt)
    }
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 14 }}
      animate={{ opacity: 1, y: 0 }}
      className="mx-auto max-w-6xl space-y-6 px-3 py-4 sm:space-y-8 sm:px-4 sm:py-8"
    >
      {/* Top Bar (Mobile-friendly wrapping) */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 sm:gap-2">
          <button
            type="button"
            onClick={onBackToChart}
            className="inline-flex cursor-pointer items-center gap-1 rounded-xl border border-white/15 bg-white/5 px-2.5 py-1.5 text-xs text-slate-300 transition hover:border-amber-400/40 hover:text-amber-100 sm:px-3 sm:py-2"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            换六亲
          </button>
          <button
            type="button"
            onClick={onRecast}
            className="inline-flex cursor-pointer items-center gap-1 rounded-xl border border-white/15 bg-white/5 px-2.5 py-1.5 text-xs text-slate-300 transition hover:border-amber-400/40 hover:text-amber-100 sm:px-3 sm:py-2"
          >
            <RotateCcw className="h-3.5 w-3.5" />
            重起卦
          </button>
        </div>

        {/* Playback Controls */}
        <div className="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            title="上一步"
            disabled={idx === 0}
            onClick={() => {
              setPlaying(false)
              setIdx((i) => Math.max(0, i - 1))
            }}
            className="cursor-pointer rounded-lg border border-white/15 bg-white/5 p-1.5 text-slate-300 disabled:opacity-30 sm:p-2"
          >
            <ChevronLeft className="h-4 w-4" />
          </button>
          <button
            type="button"
            onClick={() => {
              if (idx >= total - 1) {
                setIdx(0)
                setPlaying(true)
              } else {
                setPlaying((p) => !p)
              }
            }}
            className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-amber-400/50 bg-amber-500/15 px-3 py-1.5 text-xs font-semibold text-amber-100 hover:bg-amber-500/25"
          >
            {playing ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
            <span>{idx >= total - 1 ? '重播' : playing ? '暂停' : '继续'}</span>
          </button>
          <button
            type="button"
            title="下一步"
            disabled={idx >= total - 1}
            onClick={() => {
              setPlaying(false)
              setIdx((i) => Math.min(total - 1, i + 1))
            }}
            className="cursor-pointer rounded-lg border border-white/15 bg-white/5 p-1.5 text-slate-300 disabled:opacity-30 sm:p-2"
          >
            <ChevronRight className="h-4 w-4" />
          </button>
          <button
            type="button"
            onClick={() => setFast((f) => !f)}
            className={`cursor-pointer rounded-lg border px-2.5 py-1.5 text-xs ${
              fast ? 'border-amber-400 bg-amber-500/20 text-amber-100' : 'border-white/15 bg-white/5 text-slate-300'
            }`}
          >
            {fast ? '1.8x' : '1x'}
          </button>
          {!isFinale && (
            <button
              type="button"
              onClick={() => {
                setPlaying(false)
                setIdx(total - 1)
              }}
              className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-amber-400/35 bg-amber-500/10 px-2.5 py-1.5 text-xs text-amber-200 hover:bg-amber-500/20"
            >
              <SkipForward className="h-3.5 w-3.5" />
              直达终局
            </button>
          )}
        </div>
      </div>

      {/* ===== MAIN CINEMATIC THEATRE CONTAINER ===== */}
      <div className="glass-panel relative overflow-hidden rounded-3xl p-4 sm:p-7">
        {/* Act Indicator & Progress */}
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-amber-400" />
            <span className="font-bold text-amber-100">
              {isActShi
                ? '第一阶段 · 世爻（代表自己）生克推演'
                : isActTarget
                  ? `第二阶段 · 主事「${analysis.targetLiuQin}」与应爻推演`
                  : '终局 · 世应并列断卦'}
            </span>
          </div>
          <span className="rounded-full bg-white/10 px-2.5 py-0.5 text-[11px] text-slate-300">
            第 {idx + 1} / {total} 步
          </span>
        </div>
        <div className="mb-4 h-1.5 w-full overflow-hidden rounded-full bg-white/10">
          <motion.div
            animate={{ width: `${((idx + 1) / total) * 100}%` }}
            transition={{ duration: 0.35 }}
            className="h-full rounded-full bg-gradient-to-r from-amber-400 via-rose-400 to-sky-400"
          />
        </div>

        {/* ORIGINAL COMPACT SOURCE TABLE (Elements fly OUT from here, then fades out smoothly on Finale!) */}
        <AnimatePresence>
          {!isFinale && (
            <motion.div
              key="source-mini-table"
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: 'auto' }}
              exit={{ opacity: 0, height: 0, filter: 'blur(10px)', scale: 0.96 }}
              transition={{ duration: 0.85 }}
              className="mb-5 overflow-hidden rounded-2xl border border-amber-400/25 bg-black/50 p-3"
            >
              {/* Month & Day cosmic source chips */}
              <div className="mb-2.5 flex flex-wrap items-center justify-between gap-2 border-b border-white/10 pb-2 text-[11px]">
                <span className="text-slate-400">
                  原卦盘源表（元素从此抽离飞出）：《{chart.mainHex.name}》
                </span>
                <div className="flex flex-wrap items-center gap-1.5">
                  <motion.span
                    animate={
                      current.sourceType === 'month'
                        ? { scale: [1, 1.15, 1], boxShadow: '0 0 18px rgba(186,230,253,0.7)' }
                        : { scale: 1 }
                    }
                    className={`rounded-md border px-2 py-0.5 font-bold ${
                      current.sourceType === 'month'
                        ? 'border-sky-300 bg-sky-500/35 text-sky-100'
                        : 'border-amber-400/30 bg-amber-500/10 text-amber-200/80'
                    }`}
                  >
                    月建 · {chart.dateInfo.month.ganZhi}({chart.dateInfo.month.element})
                  </motion.span>
                  <motion.span
                    animate={
                      current.sourceType === 'day'
                        ? { scale: [1, 1.15, 1], boxShadow: '0 0 18px rgba(253,224,71,0.8)' }
                        : { scale: 1 }
                    }
                    className={`rounded-md border px-2 py-0.5 font-bold ${
                      current.sourceType === 'day'
                        ? 'border-yellow-300 bg-amber-500/40 text-yellow-100'
                        : 'border-sky-400/30 bg-sky-500/10 text-sky-200/80'
                    }`}
                  >
                    日辰 · {chart.dateInfo.day.ganZhi}({chart.dateInfo.day.element})
                  </motion.span>
                  <span className="rounded-md bg-purple-500/15 px-2 py-0.5 text-purple-200">
                    空 {chart.dateInfo.xunKong.join('')}
                  </span>
                </div>
              </div>

              {/* 6-row compact grid: 2 cols on mobile, 6 cols on desktop */}
              <div className="grid grid-cols-2 gap-1.5 sm:grid-cols-3 lg:grid-cols-6">
                {displayLines.map((line) => {
                  const isFiringSource =
                    (current.sourceType === 'line' || current.sourceType === 'changed' || current.sourceType === 'row') &&
                    current.sourceLinePos === line.pos
                  const isExtractedShi = line.isShi && shiHasStarted
                  const isExtractedTarget = line.pos === analysis.finalTarget.linePos && targetHasStarted

                  return (
                    <motion.div
                      key={line.pos}
                      animate={
                        isFiringSource
                          ? { y: -4, scale: 1.04 }
                          : { y: 0, scale: 1 }
                      }
                      className={`rounded-xl border px-2.5 py-1.5 text-[11px] transition ${
                        isFiringSource
                          ? 'border-amber-300 bg-amber-500/30 text-amber-50 shadow-[0_0_20px_rgba(251,191,36,0.45)]'
                          : isExtractedShi || isExtractedTarget
                            ? 'border-dashed border-white/15 bg-white/[0.02] text-slate-500'
                            : 'border-white/10 bg-white/[0.04] text-slate-300'
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <span className="font-semibold">
                          {line.posName}
                          {line.isShi ? '·世' : line.isYing ? '·应' : ''}
                        </span>
                        <span className="text-[10px] text-amber-300">
                          {line.isMoving ? '动' : line.isHiddenMove ? '暗动' : '静'}
                        </span>
                      </div>
                      <div className="mt-0.5 truncate font-mono text-[10px] opacity-90">
                        {line.liuQin} {line.branch}{line.element}
                        {line.isMoving && line.changed ? `→${line.changed.branch}` : ''}
                      </div>
                      {(isExtractedShi || isExtractedTarget) && !isFiringSource && (
                        <div className="mt-0.5 text-[9px] text-amber-300/65">已定位主爻</div>
                      )}
                    </motion.div>
                  )
                })}
              </div>
            </motion.div>
          )}
        </AnimatePresence>

        {/* REASON-FIRST BANNER (Always explains WHY before effect hits!) OR FINALE VERDICT STAMP */}
        <div className="mb-5">
          <AnimatePresence mode="wait">
            {isFinale ? (
              <motion.div
                key="finale-verdict"
                initial={{ opacity: 0, scale: 1.35, y: -12 }}
                animate={{ opacity: 1, scale: 1, y: 0 }}
                transition={{ type: 'spring', stiffness: 250, damping: 18 }}
                className={`mx-auto max-w-2xl rounded-2xl border px-5 py-4 text-center ${verdictStyle}`}
              >
                <div className="text-[11px] tracking-[0.22em] opacity-85">
                  断卦吉凶 · 综合评分 {analysis.verdict.score} / 100
                </div>
                <div className="font-serif-cn mt-1 text-3xl font-extrabold tracking-widest sm:text-4xl">
                  {analysis.verdict.grade}
                </div>
                <p className="mt-1.5 text-xs sm:text-sm opacity-95">{analysis.verdict.headline}</p>
              </motion.div>
            ) : (
              <motion.div
                key={current.id}
                initial={{ opacity: 0, y: -10 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: 8 }}
                transition={{ duration: 0.3 }}
                className="rounded-2xl border border-amber-400/35 bg-gradient-to-r from-black/60 via-[#151a2e]/80 to-black/60 p-4"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <span
                      className={`rounded-full border px-2.5 py-0.5 text-[11px] font-bold ${
                        ROLE_BADGE_STYLE[current.polarity] || ROLE_BADGE_STYLE.neutral
                      }`}
                    >
                      {current.roleBadge}
                    </span>
                    <span className="text-xs font-bold text-amber-100 sm:text-sm">
                      {current.reasonTitle}
                    </span>
                  </div>
                  <span className="inline-flex items-center gap-1 rounded-full bg-white/10 px-2.5 py-0.5 text-[10px] text-amber-200">
                    <BookOpen className="h-3 w-3" />
                    {subPhase === 'reason' ? '① 先看理由' : '② 化象生效中'}
                  </span>
                </div>
                <p className="mt-2 text-xs leading-relaxed text-slate-200 sm:text-sm">
                  {current.reasonDetail}
                </p>
                {subPhase === 'effect' && current.sceneDesc && (
                  <motion.div
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    className="mt-2 flex items-center gap-1.5 text-[11px] text-amber-300/90"
                  >
                    <Sparkles className="h-3.5 w-3.5 shrink-0" />
                    <span>当前意象：{current.sceneDesc}</span>
                  </motion.div>
                )}
              </motion.div>
            )}
          </AnimatePresence>
        </div>

        {/* ===== CENTRAL CHARACTER STAGE =====
            Act 1: Shi centered (big!), Act 2: Shi parked left + Target centered (big!),
            Act 3 (Finale): Shi & Target side-by-side in center! */}
        <div className="relative min-h-[300px] sm:min-h-[340px]">
          {isActShi && (
            <motion.div
              key="stage-act-shi"
              layout
              initial={{ opacity: 0, y: -30 }}
              animate={{
                opacity: 1,
                y: 0,
                x: current.phase === 'park' ? -90 : 0,
                scale: current.phase === 'park' ? 0.88 : 1,
              }}
              transition={{ duration: 0.7, ease: [0.22, 1, 0.36, 1] }}
              className="flex flex-col items-center justify-center"
            >
              <ElementFigureSVG
                actor={shiState}
                role="shi"
                gender={chart.gender}
                activeSceneKey={activeSceneForShi}
                activePolarity={current.polarity}
                isTargeted={subPhase === 'effect' && current.phase !== 'park'}
                isAssembling={current.phase === 'assemble'}
                assemblingChars={current.phase === 'assemble' ? current.flyingChars : []}
                incomingChars={subPhase === 'effect' && current.phase !== 'assemble' ? current.flyingChars : []}
                incomingSourceType={current.sourceType}
              />
            </motion.div>
          )}

          {isActTarget && (
            <div className="grid items-center gap-4 md:grid-cols-[200px_1fr]">
              {/* Parked Shi on left (compact horizontal pill on mobile, mini avatar on desktop) */}
              <motion.div
                initial={{ opacity: 0, x: -24 }}
                animate={{ opacity: 0.9, x: 0 }}
                className="flex items-center justify-between gap-3 rounded-2xl border border-amber-400/25 bg-black/40 p-3 md:flex-col md:justify-center md:text-center"
              >
                <div className="flex items-center gap-2.5 md:flex-col">
                  <span className="flex h-9 w-9 items-center justify-center rounded-full border border-amber-400/60 bg-amber-500/20 text-xs font-bold text-amber-200">
                    世
                  </span>
                  <div>
                    <div className="text-xs font-bold text-amber-100">{shiState.label}（已就位）</div>
                    <div className="text-[10px] text-slate-400">{shiState.subLabel}</div>
                  </div>
                </div>
                <div className="text-right md:w-full md:text-center">
                  <div className="text-[11px] font-semibold text-amber-200">气势 {shiState.power}</div>
                  <div className="text-[10px] text-slate-300">{shiState.statusTag}</div>
                </div>
              </motion.div>

              {/* Focused Target / Ying Avatar in Center */}
              <motion.div
                key="stage-act-target"
                layout
                initial={{ opacity: 0, y: -30 }}
                animate={{
                  opacity: 1,
                  y: 0,
                  x: current.phase === 'park' ? 60 : 0,
                  scale: current.phase === 'park' ? 0.9 : 1,
                }}
                transition={{ duration: 0.7 }}
                className="flex flex-col items-center justify-center"
              >
                <ElementFigureSVG
                  actor={targetState}
                  role="target"
                  gender={chart.gender}
                  activeSceneKey={activeSceneForTarget}
                  activePolarity={current.polarity}
                  isTargeted={subPhase === 'effect' && current.phase !== 'park'}
                  isAssembling={current.phase === 'assemble'}
                  assemblingChars={current.phase === 'assemble' ? current.flyingChars : []}
                  incomingChars={subPhase === 'effect' && current.phase !== 'assemble' ? current.flyingChars : []}
                  incomingSourceType={current.sourceType}
                />
              </motion.div>
            </div>
          )}

          {isFinale && (
            <motion.div
              key="stage-finale-pair"
              initial={{ opacity: 0, scale: 0.95 }}
              animate={{ opacity: 1, scale: 1 }}
              transition={{ duration: 0.65 }}
              className="space-y-4"
            >
              <div className="grid grid-cols-2 items-start gap-2.5 sm:grid-cols-[1fr_auto_1fr] sm:items-center sm:gap-5">
                <div className="flex justify-center">
                  <ElementFigureSVG actor={shiState} role="shi" gender={chart.gender} compact />
                </div>

                {/* Desktop Center Shi-Ying Relation */}
                <div className="mx-auto hidden max-w-[220px] rounded-2xl border border-amber-400/35 bg-amber-500/10 px-4 py-3 text-center sm:block">
                  <div className="text-[11px] font-semibold text-amber-300">世用关系</div>
                  <div className="mt-1 text-xs leading-relaxed text-amber-50">
                    {analysis.verdict.shiYingRelation}
                  </div>
                  {!analysis.yongOnYing && (
                    <div className="mt-2 border-t border-white/10 pt-2 text-[10px] text-cyan-200/85">
                      {analysis.yingLineSummary}
                    </div>
                  )}
                </div>

                <div className="flex justify-center">
                  <ElementFigureSVG actor={targetState} role="target" gender={chart.gender} compact />
                </div>
              </div>

              {/* Mobile Compact Shi-Ying Relation strip below the side-by-side pair */}
              <div className="rounded-xl border border-amber-400/30 bg-amber-500/10 px-3.5 py-2 text-center text-[11px] text-amber-50 sm:hidden">
                <span className="font-semibold text-amber-300">世用关系：</span>
                {analysis.verdict.shiYingRelation}
              </div>
            </motion.div>
          )}
        </div>

        {/* UNDER BOTH CHARACTERS' FEET: 应期与具体日期/月份 + 理由 */}
        <AnimatePresence>
          {isFinale && (
            <motion.div
              initial={{ opacity: 0, y: 18 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.25 }}
              className="mt-6 rounded-2xl border border-amber-400/45 bg-gradient-to-b from-amber-500/15 to-black/55 p-4 text-center sm:p-5"
            >
              <div className="inline-flex items-center gap-1.5 text-xs font-semibold tracking-widest text-amber-300">
                <Clock className="h-3.5 w-3.5" />
                推演应期与具体公历日期 / 月份
              </div>
              <div className="font-serif-cn mt-1.5 text-xl font-bold text-amber-50 sm:text-2xl">
                {analysis.yingQiShort}
              </div>

              {(analysis.yingQiDatesShort || analysis.yingQiMonthsShort) && (
                <div className="mx-auto mt-3 flex max-w-3xl flex-col items-center justify-center gap-2 sm:flex-row sm:flex-wrap">
                  {analysis.yingQiDatesShort && (
                    <span className="rounded-xl border border-sky-400/40 bg-sky-500/15 px-3 py-1.5 text-xs font-semibold text-sky-100">
                      {analysis.yingQiDatesShort}
                    </span>
                  )}
                  {analysis.yingQiMonthsShort && (
                    <span className="rounded-xl border border-emerald-400/40 bg-emerald-500/15 px-3 py-1.5 text-xs font-semibold text-emerald-100">
                      {analysis.yingQiMonthsShort}
                    </span>
                  )}
                </div>
              )}

              <p className="mx-auto mt-2.5 max-w-3xl text-xs leading-relaxed text-slate-200/90 sm:text-sm">
                {analysis.yingQiReasonShort}
              </p>
            </motion.div>
          )}
        </AnimatePresence>

        {/* Scroll down hint */}
        <div className="mt-5 flex justify-center">
          <a
            href="#full-report"
            className="inline-flex items-center gap-1 text-xs text-amber-300/80 transition hover:text-amber-200"
          >
            <span>向下滚动查看完整文字报告与 AI 深度复核解析</span>
            <ChevronDown className="h-3.5 w-3.5 animate-bounce" />
          </a>
        </div>
      </div>

      {/* ===== FULL DETAILED REPORT (SCROLL DOWN) ===== */}
      <div id="full-report" className="glass-panel rounded-3xl p-4 sm:p-8">
        <div className="mb-6 flex flex-col gap-4 border-b border-amber-400/20 pb-5 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <span className="text-xs tracking-widest text-amber-300/75">完整断卦报告</span>
            <h3 className="font-serif-cn gold-text mt-1 text-xl font-bold sm:text-3xl">
              《{chart.mainHex.name}》·「{analysis.targetLiuQin}」深度解析报告
            </h3>
          </div>

          <button
            type="button"
            onClick={handleOpenDeepSeekReport}
            className="gold-btn inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl px-5 py-3 text-xs font-bold text-[#150f05] sm:w-auto sm:text-sm"
          >
            <Bot className="h-4 w-4" />
            <span>AI 深度解析 & 检查对不对</span>
            <Copy className="h-3.5 w-3.5" />
            <ExternalLink className="h-3.5 w-3.5" />
          </button>
        </div>

        {/* YingQi Candidate Cards */}
        <div className="mb-6">
          <h4 className="mb-3 text-sm font-bold text-amber-200">重点候选应期（含具体公历日期与月份）</h4>
          <div className="grid gap-3 md:grid-cols-3">
            {analysis.yingQiList.map((yq, i) => (
              <div key={i} className="rounded-2xl border border-amber-400/25 bg-black/35 p-4">
                <div className="flex items-center justify-between gap-2">
                  <span className="rounded bg-amber-500/20 px-2 py-0.5 text-[11px] font-semibold text-amber-200">
                    {yq.ruleName}
                  </span>
                  <span className="font-mono text-xs text-amber-300">{yq.branches.join(' / ')}</span>
                </div>
                <div className="mt-2 text-sm font-bold text-amber-50">{yq.timeHint}</div>
                {yq.upcomingDates && yq.upcomingDates.length > 0 && (
                  <div className="mt-2 rounded-lg border border-sky-400/25 bg-sky-500/10 px-2.5 py-1.5 text-[11px] text-sky-100">
                    <span className="font-semibold text-sky-300">近期公历日：</span>
                    {yq.upcomingDates.join(' / ')}
                  </div>
                )}
                {yq.upcomingMonths && yq.upcomingMonths.length > 0 && (
                  <div className="mt-1.5 rounded-lg border border-emerald-400/25 bg-emerald-500/10 px-2.5 py-1.5 text-[11px] text-emerald-100">
                    <span className="font-semibold text-emerald-300">中期公历月：</span>
                    {yq.upcomingMonths.join(' / ')}
                  </div>
                )}
                <p className="mt-2 text-xs leading-relaxed text-slate-300">{yq.reason}</p>
              </div>
            ))}
          </div>
        </div>

        {/* Report Sections */}
        <div className="space-y-4 sm:space-y-5">
          {analysis.reportSections.map((sec, i) => (
            <div key={i} className="rounded-2xl border border-white/10 bg-black/30 p-4 sm:p-5">
              <h4 className="font-serif-cn text-base font-bold text-amber-100 sm:text-lg">{sec.title}</h4>
              <p className="mt-2 text-xs leading-relaxed text-slate-200 sm:text-sm">{sec.content}</p>
              {sec.bullets && sec.bullets.length > 0 && (
                <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-300 sm:text-sm">
                  {sec.bullets.map((b, bi) => (
                    <li key={bi} className="flex items-start gap-2">
                      <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-amber-400" />
                      <span>{b}</span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          ))}
        </div>

        {/* Bottom DeepSeek CTA */}
        <div className="mt-7 flex flex-col items-center justify-between gap-4 rounded-2xl border border-sky-400/35 bg-sky-500/10 p-4 sm:flex-row sm:p-5">
          <div>
            <div className="text-sm font-bold text-sky-100">
              想让 AI 结合你的现实背景复核排盘与断语？
            </div>
            <p className="mt-1 text-xs text-sky-200/80">
              点击按钮会自动复制完整排盘、特殊生克、系统结论及复核指令，并跳转至 chat.deepseek.com，直接粘贴发送即可。
            </p>
          </div>
          <button
            type="button"
            onClick={handleOpenDeepSeekReport}
            className="inline-flex w-full shrink-0 cursor-pointer items-center justify-center gap-2 rounded-xl border border-sky-300/60 bg-sky-500/25 px-5 py-3 text-xs font-bold text-sky-50 transition hover:bg-sky-500/35 sm:w-auto"
          >
            <Bot className="h-4 w-4" />
            <span>复制结果并跳转 DeepSeek 解析</span>
            <ExternalLink className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </motion.div>
  )
}
