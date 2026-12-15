import React, { useEffect, useMemo, useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import {
  FastForward,
  Sparkles,
  Check,
  Play,
  Pause,
  ChevronLeft,
  ChevronRight,
  Compass,
} from 'lucide-react'
import type { DivinationChart } from '../types'

interface PaipanAnimationStageProps {
  chart: DivinationChart
  onComplete: () => void
}

interface KeyframeSpec {
  id: string
  tag: string
  title: string
  reason: string
  mode: 'assemble' | 'evolve' | 'change' | 'najia'
  lines: boolean[] // bottom to top: true=阳(一长横), false=阴(两短横)
  changedLines?: boolean[]
  flippedPositions: number[] // 1..6
  hexTitle: string
  hexSub: string
  shiPos?: number
  yingPos?: number
}

const ELEM_COLOR: Record<string, string> = {
  木: 'text-emerald-300',
  火: 'text-rose-300',
  土: 'text-amber-300',
  金: 'text-slate-100',
  水: 'text-sky-300',
}

/**
 * MorphingYaoBar animates smoothly between 一长横 (Yang: gap=0) and 两短横 (Yin: gap=22px),
 * with a glowing burst whenever the bar flips in the current keyframe.
 */
const MorphingYaoBar: React.FC<{
  isYang: boolean
  isFlipped?: boolean
  isMoving?: boolean
  tone?: 'gold' | 'rose'
  scattered?: boolean
  scatterOffset?: number
}> = ({ isYang, isFlipped = false, isMoving = false, tone = 'gold', scattered = false, scatterOffset = 0 }) => {
  const barGrad =
    tone === 'rose'
      ? isMoving
        ? 'from-rose-400 via-amber-300 to-rose-400'
        : 'from-rose-300/65 to-rose-400/65'
      : isFlipped || isMoving
        ? 'from-amber-200 via-amber-400 to-rose-400'
        : isYang
          ? 'from-amber-200 via-amber-300 to-amber-200'
          : 'from-sky-200 via-cyan-200 to-sky-300'

  return (
    <motion.div
      animate={{
        x: scattered ? scatterOffset : 0,
        opacity: scattered ? 0.5 : 1,
        scaleY: isFlipped ? [1, 1.35, 1] : 1,
      }}
      transition={{ duration: 0.65, ease: [0.22, 1, 0.36, 1] }}
      className="relative flex h-4 w-full items-center justify-center"
    >
      {/* Flash ring when flipping between 一长横 and 两短横 */}
      <AnimatePresence>
        {isFlipped && (
          <motion.div
            key="flip-spark"
            initial={{ opacity: 0.95, scale: 0.6 }}
            animate={{ opacity: 0, scale: 1.5 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.75 }}
            className="pointer-events-none absolute inset-x-0 h-5 rounded-full bg-amber-300/35 blur-sm"
          />
        )}
      </AnimatePresence>

      <motion.div
        animate={{ gap: isYang ? '0px' : '18px' }}
        transition={{ type: 'spring', stiffness: 220, damping: 22 }}
        className="flex w-full items-center"
      >
        <motion.div
          layout
          className={`h-3 flex-1 bg-gradient-to-r ${barGrad} ${
            isYang ? 'rounded-l-sm rounded-r-none' : 'rounded-sm'
          } ${isFlipped ? 'shadow-[0_0_16px_rgba(251,191,36,0.85)]' : ''}`}
        />
        <motion.div
          layout
          className={`h-3 flex-1 bg-gradient-to-r ${barGrad} ${
            isYang ? 'rounded-r-sm rounded-l-none' : 'rounded-sm'
          } ${isFlipped ? 'shadow-[0_0_16px_rgba(251,191,36,0.85)]' : ''}`}
        />
      </motion.div>

      {/* Center break/weld indicator */}
      {isFlipped && (
        <motion.span
          initial={{ scale: 0, opacity: 1 }}
          animate={{ scale: [0.8, 1.4, 0], opacity: [1, 0.9, 0] }}
          transition={{ duration: 0.7 }}
          className="pointer-events-none absolute h-4 w-4 rounded-full bg-amber-200 blur-[1px]"
        />
      )}
    </motion.div>
  )
}

export const PaipanAnimationStage: React.FC<PaipanAnimationStageProps> = ({ chart, onComplete }) => {
  const mainBools = useMemo(() => chart.lines.map((l) => l.isYang), [chart.lines])
  const changedBools = useMemo(
    () => chart.lines.map((l) => (l.changed ? l.changed.isYang : l.isYang)),
    [chart.lines]
  )

  // Build ordered keyframe storyboard: Reason first -> Visual morph!
  const keyframes = useMemo<KeyframeSpec[]>(() => {
    const list: KeyframeSpec[] = []

    // Step 1: Six manual lines fly together to form Lower + Upper trigrams = Main Hexagram
    list.push({
      id: 'kf-assemble',
      tag: '第一步 · 六爻聚卦',
      title: `一长横、两短横重组为《${chart.mainHex.name}》`,
      reason: `依据你手动摇出的六爻自下而上排布：初至三爻合为下卦「${chart.mainHex.lowerName}${chart.mainHex.lowerSymbol}」，四至上爻合为上卦「${chart.mainHex.upperName}${chart.mainHex.upperSymbol}」，定格东八区 ${chart.dateInfo.month.ganZhi}月 ${chart.dateInfo.day.ganZhi}日（旬空${chart.dateInfo.xunKong.join('')}）。`,
      mode: 'assemble',
      lines: mainBools,
      flippedPositions: [],
      hexTitle: chart.mainHex.name,
      hexSub: `上${chart.mainHex.upperName}${chart.mainHex.upperSymbol} · 下${chart.mainHex.lowerName}${chart.mainHex.lowerSymbol}`,
    })

    // Step 2..N: Palace Evolution steps (逐爻翻变寻宫定世应!)
    const evo = chart.palaceEvolution || []
    evo.forEach((frame, i) => {
      const flipped =
        frame.flippedPos === 123
          ? [1, 2, 3]
          : frame.flippedPos > 0
            ? [frame.flippedPos]
            : []
      list.push({
        id: `kf-evo-${i}`,
        tag: `寻宫定世 ${i + 1}/${evo.length} · ${frame.stepName}`,
        title:
          i === 0
            ? `溯源本宫纯卦《${frame.hexName}》`
            : flipped.length === 3
              ? `内卦三爻齐变 → 《${frame.hexName}》`
              : `第 ${flipped[0]} 爻横线演化 → 《${frame.hexName}》`,
        reason: frame.reason,
        mode: 'evolve',
        lines: frame.lines,
        flippedPositions: flipped,
        hexTitle: frame.hexName,
        hexSub: `${chart.mainHex.palaceName}(${chart.mainHex.palaceElement}) · 世在${frame.shiPos}爻 / 应在${frame.yingPos}爻`,
        shiPos: frame.shiPos,
        yingPos: frame.yingPos,
      })
    })

    // Step N+1: Moving lines split/fuse into Changed Hexagram
    if (chart.hasMoving && chart.changedHex) {
      const movingDesc = chart.movingPositions
        .map((p) => {
          const l = chart.lines[p - 1]
          return l.code === 9 ? `${l.posName}老阳(长横裂两短横)` : `${l.posName}老阴(两短横合一长横)`
        })
        .join('、')
      list.push({
        id: 'kf-change',
        tag: '动爻演化 · 之卦成形',
        title: `动爻阴阳演化 → 化出《${chart.changedHex.name}》`,
        reason: `六爻「阳极变阴、阴极变阳」：${movingDesc}，其余静爻平移不变，由此演化出变卦《${chart.changedHex.name}》反映后期走势。`,
        mode: 'change',
        lines: mainBools,
        changedLines: changedBools,
        flippedPositions: chart.movingPositions,
        hexTitle: chart.mainHex.name,
        hexSub: `动变 → 《${chart.changedHex.name}》`,
        shiPos: chart.mainHex.shiPos,
        yingPos: chart.mainHex.yingPos,
      })
    }

    // Final Step: NaJia + LiuQin + SixGods + Shi/Ying lock
    list.push({
      id: 'kf-najia',
      tag: '终步 · 纳甲装卦与世应锁定',
      title: `装填六亲六神 · 重点定世(${chart.mainHex.shiPos}爻)定应(${chart.mainHex.yingPos}爻)`,
      reason: `${chart.shiExplain} ${chart.yingExplain}`,
      mode: 'najia',
      lines: mainBools,
      changedLines: chart.hasMoving ? changedBools : undefined,
      flippedPositions: [],
      hexTitle: chart.mainHex.name,
      hexSub: `${chart.mainHex.palaceName}(${chart.mainHex.palaceElement}) · ${chart.mainHex.generation}卦`,
      shiPos: chart.mainHex.shiPos,
      yingPos: chart.mainHex.yingPos,
    })

    return list
  }, [chart, mainBools, changedBools])

  const [kfIdx, setKfIdx] = useState(0)
  // Two sub-phases per keyframe: 'reason' (show why first!) -> 'morph' (play line transformation!)
  const [subPhase, setSubPhase] = useState<'reason' | 'morph'>('reason')
  const [playing, setPlaying] = useState(true)
  const [fast, setFast] = useState(false)

  const current = keyframes[Math.min(kfIdx, keyframes.length - 1)]
  const prevFrame = kfIdx > 0 ? keyframes[kfIdx - 1] : null
  const isLast = kfIdx === keyframes.length - 1

  // Trigger reason -> morph choreography on each keyframe change
  useEffect(() => {
    setSubPhase('reason')
    const reasonMs = fast ? 550 : 1050
    const t = setTimeout(() => setSubPhase('morph'), reasonMs)
    return () => clearTimeout(t)
  }, [kfIdx, fast])

  // Auto-advance keyframes when playing
  useEffect(() => {
    if (!playing || isLast) return
    const totalMs =
      current.mode === 'evolve'
        ? fast
          ? 1350
          : 2350
        : fast
          ? 1650
          : 2800
    const t = setTimeout(() => {
      setKfIdx((i) => Math.min(i + 1, keyframes.length - 1))
    }, totalMs)
    return () => clearTimeout(t)
  }, [kfIdx, playing, fast, isLast, current.mode, keyframes.length])

  // Which lines are currently shown on screen?
  // During 'reason' subPhase of an 'evolve' frame, show the BEFORE lines, then morph to AFTER lines when subPhase==='morph'!
  const displayedMainLines =
    current.mode === 'evolve' && subPhase === 'reason' && prevFrame
      ? prevFrame.lines
      : current.lines

  const displayedChangedLines =
    current.mode === 'change' && subPhase === 'reason'
      ? mainBools // starts identical to main hex, then morphs moving bars!
      : current.changedLines

  const displayOrder = [5, 4, 3, 2, 1, 0] // 上爻 -> 初爻

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      className="mx-auto max-w-5xl px-3 py-4 sm:px-4 sm:py-8"
    >
      {/* Top Bar */}
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <Compass className="h-5 w-5 animate-spin-slow text-amber-400" />
          <span className="font-serif-cn text-base font-bold text-amber-100 sm:text-lg">
            六爻排盘演绎
          </span>
          <span className="rounded-full bg-amber-500/15 px-2.5 py-0.5 text-[11px] text-amber-300">
            {kfIdx + 1} / {keyframes.length}
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            disabled={kfIdx === 0}
            onClick={() => {
              setPlaying(false)
              setKfIdx((i) => Math.max(0, i - 1))
            }}
            className="cursor-pointer rounded-lg border border-white/15 bg-white/5 p-1.5 text-slate-300 disabled:opacity-30"
          >
            <ChevronLeft className="h-4 w-4" />
          </button>
          <button
            type="button"
            onClick={() => {
              if (isLast) {
                setKfIdx(0)
                setPlaying(true)
              } else {
                setPlaying((p) => !p)
              }
            }}
            className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-amber-400/45 bg-amber-500/15 px-2.5 py-1.5 text-xs text-amber-100"
          >
            {playing && !isLast ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
            <span>{isLast ? '重放' : playing ? '暂停' : '继续'}</span>
          </button>
          <button
            type="button"
            disabled={isLast}
            onClick={() => {
              setPlaying(false)
              setKfIdx((i) => Math.min(keyframes.length - 1, i + 1))
            }}
            className="cursor-pointer rounded-lg border border-white/15 bg-white/5 p-1.5 text-slate-300 disabled:opacity-30"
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
            {fast ? '2x' : '1x'}
          </button>
          <button
            type="button"
            onClick={onComplete}
            className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-amber-400/35 bg-amber-500/10 px-2.5 py-1.5 text-xs text-amber-200 hover:bg-amber-500/20"
          >
            <FastForward className="h-3.5 w-3.5" />
            跳过
          </button>
        </div>
      </div>

      {/* Progress Track */}
      <div className="mb-4 flex gap-1.5">
        {keyframes.map((k, i) => (
          <button
            key={k.id}
            type="button"
            onClick={() => {
              setPlaying(false)
              setKfIdx(i)
            }}
            className={`h-1.5 flex-1 cursor-pointer rounded-full transition ${
              i === kfIdx
                ? 'bg-amber-400 shadow-[0_0_10px_rgba(251,191,36,0.7)]'
                : i < kfIdx
                  ? 'bg-emerald-400/70'
                  : 'bg-white/10'
            }`}
          />
        ))}
      </div>

      {/* Main Keyframe Stage */}
      <div className="glass-panel relative overflow-hidden rounded-3xl p-4 sm:p-7">
        {/* REASON-FIRST BANNER (Always explains WHY before morphing!) */}
        <AnimatePresence mode="wait">
          <motion.div
            key={current.id}
            initial={{ opacity: 0, y: -12 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 8 }}
            transition={{ duration: 0.35 }}
            className="mb-5 rounded-2xl border border-amber-400/40 bg-gradient-to-r from-amber-500/15 via-black/50 to-sky-500/10 p-4"
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1.5 rounded-full bg-amber-400/20 px-2.5 py-0.5 text-[11px] font-bold text-amber-200">
                <Sparkles className="h-3 w-3" />
                {current.tag}
              </span>
              <span className="text-[11px] text-amber-300/80">
                {subPhase === 'reason' ? '① 排盘依据' : '② 卦象演化中'}
              </span>
            </div>
            <h3 className="font-serif-cn mt-2 text-lg font-bold text-amber-50 sm:text-xl">
              {current.title}
            </h3>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-200/90 sm:text-sm">
              {current.reason}
            </p>
          </motion.div>
        </AnimatePresence>

        {/* East-8 Time Strip */}
        <div className="mb-5 flex flex-wrap items-center justify-center gap-1.5 text-[11px] sm:gap-2 sm:text-xs">
          <span className="rounded-lg bg-white/[0.06] px-2.5 py-1 text-slate-300">
            {chart.dateInfo.solarDate} {chart.dateInfo.solarTime}
          </span>
          <span className="rounded-lg border border-amber-400/50 bg-amber-500/15 px-2.5 py-1 font-bold text-amber-200">
            月建 {chart.dateInfo.month.ganZhi}
          </span>
          <span className="rounded-lg border border-sky-400/50 bg-sky-500/15 px-2.5 py-1 font-bold text-sky-200">
            日辰 {chart.dateInfo.day.ganZhi}
          </span>
          <span className="rounded-lg border border-purple-400/40 bg-purple-500/15 px-2.5 py-1 text-purple-200">
            旬空 {chart.dateInfo.xunKong.join('')}
          </span>
        </div>

        {/* Visual Hexagram Morphing Arena */}
        <div
          className={`grid items-center gap-5 ${
            displayedChangedLines ? 'md:grid-cols-[1fr_auto_1fr]' : 'mx-auto max-w-lg grid-cols-1'
          }`}
        >
          {/* Primary / Evolving Hexagram */}
          <div className="rounded-2xl border border-amber-400/30 bg-black/50 p-4 sm:p-5">
            <div className="mb-3.5 flex items-center justify-between gap-2">
              <div>
                <div className="text-[11px] text-amber-300/75">
                  {current.mode === 'evolve' ? '八宫演化当前卦' : '本卦'}
                </div>
                <AnimatePresence mode="wait">
                  <motion.div
                    key={current.hexTitle + subPhase}
                    initial={{ opacity: 0, y: 6 }}
                    animate={{ opacity: 1, y: 0 }}
                    className="font-serif-cn gold-text text-xl font-bold sm:text-2xl"
                  >
                    {current.mode === 'evolve' && subPhase === 'reason' && prevFrame
                      ? prevFrame.hexTitle
                      : current.hexTitle}
                  </motion.div>
                </AnimatePresence>
              </div>
              <div className="text-right text-[11px] text-slate-300">{current.hexSub}</div>
            </div>

            <div className="space-y-2.5">
              {displayOrder.map((idx) => {
                const pos = idx + 1
                const line = chart.lines[idx]
                const isYang = displayedMainLines[idx]
                const isFlippingNow =
                  subPhase === 'morph' &&
                  current.mode === 'evolve' &&
                  current.flippedPositions.includes(pos)
                const isShiHere =
                  current.shiPos === pos && (current.mode === 'najia' || subPhase === 'morph')
                const isYingHere =
                  current.yingPos === pos && (current.mode === 'najia' || subPhase === 'morph')
                const scatterOffset = (idx % 2 === 0 ? -1 : 1) * (24 + idx * 6)

                return (
                  <motion.div
                    key={pos}
                    layout
                    className={`flex items-center gap-2 rounded-xl border px-2.5 py-2 transition sm:gap-3 sm:px-3 ${
                      isFlippingNow
                        ? 'border-amber-300 bg-amber-500/20 shadow-[0_0_24px_rgba(251,191,36,0.35)]'
                        : isShiHere
                          ? 'border-amber-400/80 bg-amber-500/15'
                          : isYingHere
                            ? 'border-cyan-400/80 bg-cyan-500/12'
                            : 'border-white/5 bg-white/[0.025]'
                    }`}
                  >
                    {/* Left Label */}
                    <div className="w-16 shrink-0 text-[11px] sm:w-24 sm:text-xs">
                      {current.mode === 'najia' ? (
                        <div className="flex items-center gap-1">
                          <span className="hidden text-slate-400 sm:inline">{line.sixGod}</span>
                          <span className={`font-semibold ${ELEM_COLOR[line.element] || ''}`}>
                            {line.liuQin}{line.branch}
                          </span>
                        </div>
                      ) : (
                        <span className="text-slate-400">{line.posName}</span>
                      )}
                    </div>

                    {/* Morphing Bar */}
                    <div className="flex-1">
                      <MorphingYaoBar
                        isYang={isYang}
                        isFlipped={isFlippingNow}
                        isMoving={current.mode !== 'evolve' && line.isMoving}
                        scattered={current.mode === 'assemble' && subPhase === 'reason'}
                        scatterOffset={scatterOffset}
                      />
                    </div>

                    {/* Right Marker: Flip badge or Shi/Ying badge */}
                    <div className="w-12 shrink-0 text-right text-[11px]">
                      {isFlippingNow ? (
                        <motion.span
                          initial={{ scale: 0.5 }}
                          animate={{ scale: 1 }}
                          className="inline-block rounded bg-amber-400 px-1.5 py-0.5 font-extrabold text-[#160e02]"
                        >
                          {isYang ? '合阳' : '裂阴'}
                        </motion.span>
                      ) : isShiHere ? (
                        <motion.span
                          layoutId="shi-marker"
                          className="inline-block rounded bg-amber-400 px-1.5 py-0.5 font-extrabold text-[#160e02]"
                        >
                          世爻
                        </motion.span>
                      ) : isYingHere ? (
                        <motion.span
                          layoutId="ying-marker"
                          className="inline-block rounded bg-cyan-400 px-1.5 py-0.5 font-extrabold text-[#041b24]"
                        >
                          应爻
                        </motion.span>
                      ) : current.mode !== 'evolve' && line.isMoving ? (
                        <span className="font-bold text-amber-300">
                          {line.code === 9 ? '○ 动' : '× 动'}
                        </span>
                      ) : null}
                    </div>
                  </motion.div>
                )
              })}
            </div>
          </div>

          {/* Morphing Arrow */}
          {displayedChangedLines && chart.changedHex && (
            <div className="flex flex-row items-center justify-center gap-2 text-amber-300 md:flex-col">
              <Sparkles className="h-4 w-4 animate-pulse" />
              <span className="text-xs tracking-widest">动爻变形</span>
              <span className="text-lg font-bold md:rotate-0 rotate-90">→</span>
            </div>
          )}

          {/* Changed Hexagram with real-time moving bar morph */}
          {displayedChangedLines && chart.changedHex && (
            <motion.div
              initial={{ opacity: 0, x: 24 }}
              animate={{ opacity: 1, x: 0 }}
              className="rounded-2xl border border-rose-400/30 bg-black/50 p-4 sm:p-5"
            >
              <div className="mb-3.5 flex items-center justify-between gap-2">
                <div>
                  <div className="text-[11px] text-rose-300/75">变卦（之卦）</div>
                  <div className="font-serif-cn text-xl font-bold text-rose-100 sm:text-2xl">
                    {chart.changedHex.name}
                  </div>
                </div>
                <div className="text-right text-[11px] text-rose-200/75">
                  {chart.changedHex.palaceName}({chart.changedHex.palaceElement})
                </div>
              </div>

              <div className="space-y-2.5">
                {displayOrder.map((idx) => {
                  const pos = idx + 1
                  const line = chart.lines[idx]
                  const ch = line.changed
                  if (!ch) return null
                  const isYang = displayedChangedLines[idx]
                  const isMorphingChange =
                    current.mode === 'change' && subPhase === 'morph' && line.isMoving

                  return (
                    <div
                      key={pos}
                      className={`flex items-center gap-2 rounded-xl border px-2.5 py-2 sm:gap-3 sm:px-3 ${
                        line.isMoving
                          ? 'border-rose-400/50 bg-rose-500/12'
                          : 'border-white/5 bg-white/[0.02] opacity-55'
                      }`}
                    >
                      <div className="w-16 shrink-0 text-[11px] sm:w-20 sm:text-xs">
                        {current.mode === 'najia' ? (
                          <span className={ELEM_COLOR[ch.element] || ''}>
                            {ch.liuQin}{ch.branch}
                          </span>
                        ) : (
                          <span className="text-slate-400">{line.posName}</span>
                        )}
                      </div>
                      <div className="flex-1">
                        <MorphingYaoBar
                          isYang={isYang}
                          isFlipped={isMorphingChange}
                          isMoving={line.isMoving}
                          tone="rose"
                        />
                      </div>
                      <div className="w-14 shrink-0 text-right text-[10px] font-semibold text-amber-200">
                        {line.isMoving
                          ? current.mode === 'najia'
                            ? ch.changeRelation.split('·')[0]
                            : isMorphingChange
                              ? isYang
                                ? '阴变阳'
                                : '阳变阴'
                              : '动变'
                          : '静'}
                      </div>
                    </div>
                  )
                })}
              </div>
            </motion.div>
          )}
        </div>

        {/* Final Keyframe CTA */}
        {isLast && (
          <motion.div
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            className="mt-6 flex justify-center"
          >
            <button
              type="button"
              onClick={onComplete}
              className="gold-btn inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl px-8 py-3.5 text-sm font-bold tracking-widest text-[#150f05] sm:w-auto"
            >
              <Check className="h-4 w-4" />
              进入全景卦盘与选六亲断卦
            </button>
          </motion.div>
        )}
      </div>
    </motion.div>
  )
}
