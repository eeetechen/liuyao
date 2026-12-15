import React, { useState } from 'react'
import { motion } from 'framer-motion'
import {
  Bot,
  Sparkles,
  RotateCcw,
  CheckCircle2,
  AlertTriangle,
  Info,
  Flame,
  ExternalLink,
  Copy,
} from 'lucide-react'
import type { DivinationChart, LiuQinOption, RelationItem } from '../types'
import { copyAndOpenDeepSeek } from '../utils/clipboard'

interface ChartOverviewStageProps {
  chart: DivinationChart
  relations: RelationItem[]
  askLiuQinPrompt: string
  liuQinOptions: LiuQinOption[]
  selectedLiuQin: string
  onSelectLiuQin: (lq: string) => void
  onStartAnalysis: () => void
  analyzing: boolean
  onRecast: () => void
  onReplayPaipan: () => void
  onNotify: (msg: string, fallbackCopyText?: string) => void
}

const ELEM_BADGE: Record<string, string> = {
  木: 'text-emerald-300 border-emerald-400/35 bg-emerald-500/10',
  火: 'text-rose-300 border-rose-400/35 bg-rose-500/10',
  土: 'text-amber-300 border-amber-400/35 bg-amber-500/10',
  金: 'text-slate-100 border-slate-300/35 bg-slate-400/10',
  水: 'text-sky-300 border-sky-400/35 bg-sky-500/10',
}

const SIX_GOD_COLOR: Record<string, string> = {
  青龙: 'text-emerald-300',
  朱雀: 'text-rose-300',
  勾陈: 'text-amber-300',
  螣蛇: 'text-purple-300',
  白虎: 'text-slate-100',
  玄武: 'text-sky-300',
}

const IMPACT_STYLE: Record<string, { border: string; badge: string; label: string }> = {
  positive: { border: 'border-emerald-400/35 bg-emerald-500/[0.06]', badge: 'bg-emerald-500/20 text-emerald-200', label: '吉/助益' },
  negative: { border: 'border-rose-400/35 bg-rose-500/[0.06]', badge: 'bg-rose-500/20 text-rose-200', label: '克/阻滞' },
  mixed: { border: 'border-amber-400/35 bg-amber-500/[0.06]', badge: 'bg-amber-500/20 text-amber-200', label: '双面/变动' },
  neutral: { border: 'border-sky-400/25 bg-sky-500/[0.05]', badge: 'bg-sky-500/20 text-sky-200', label: '参考状态' },
}

export const ChartOverviewStage: React.FC<ChartOverviewStageProps> = ({
  chart,
  relations,
  askLiuQinPrompt,
  liuQinOptions,
  selectedLiuQin,
  onSelectLiuQin,
  onStartAnalysis,
  analyzing,
  onRecast,
  onReplayPaipan,
  onNotify,
}) => {
  const [activeCategory, setActiveCategory] = useState<string>('全部')
  const [mobileTableMode, setMobileTableMode] = useState(false)
  const displayLines = [...chart.lines].reverse()

  const categories = ['全部', ...Array.from(new Set(relations.map((r) => r.category)))]
  const filteredRelations =
    activeCategory === '全部' ? relations : relations.filter((r) => r.category === activeCategory)

  const handleAskAIForLiuQin = async () => {
    const { copied } = await copyAndOpenDeepSeek(askLiuQinPrompt)
    if (copied) {
      onNotify('选六亲提示词已复制到剪贴板，已为你打开 DeepSeek，直接粘贴发送即可！')
    } else {
      onNotify('已打开 DeepSeek；当前环境自动复制受限，请手动复制下方提示词。', askLiuQinPrompt)
    }
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 16 }}
      animate={{ opacity: 1, y: 0 }}
      className="mx-auto max-w-6xl space-y-6 px-4 py-6 sm:py-8"
    >
      {/* Top Action Bar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-serif-cn gold-text text-2xl font-bold sm:text-3xl">
            全景排盘详表 · 《{chart.mainHex.name}》
            {chart.changedHex ? ` 之 《${chart.changedHex.name}》` : '（静卦）'}
          </h2>
          <p className="mt-1 text-xs text-slate-400">
            求测人：{chart.gender}性{chart.question ? ` · 所问：${chart.question}` : ''} · 起卦时间：{chart.dateInfo.solarDate} {chart.dateInfo.solarTime} ({chart.dateInfo.timezone})
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={onReplayPaipan}
            className="cursor-pointer rounded-xl border border-white/15 bg-white/5 px-3 py-2 text-xs text-slate-300 transition hover:border-amber-400/40 hover:text-amber-100"
          >
            重看排盘动效
          </button>
          <button
            type="button"
            onClick={onRecast}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border border-white/15 bg-white/5 px-3 py-2 text-xs text-slate-300 transition hover:border-amber-400/40 hover:text-amber-100"
          >
            <RotateCcw className="h-3.5 w-3.5" />
            重新起卦
          </button>
        </div>
      </div>

      {/* SECTION 1: 大表格（事无巨细） */}
      <div className="glass-panel overflow-hidden rounded-3xl">
        {/* Four Pillars & Hexagram Meta Header */}
        <div className="grid gap-4 border-b border-amber-400/20 bg-black/35 p-4 sm:grid-cols-2 lg:grid-cols-4 sm:p-5">
          <div>
            <div className="text-[11px] text-slate-400">公历 / 农历 / 节气</div>
            <div className="mt-1 text-sm font-semibold text-amber-100">
              {chart.dateInfo.solarDate} {chart.dateInfo.solarTime}
            </div>
            <div className="mt-0.5 text-xs text-slate-300">
              {chart.dateInfo.lunarText} · <span className="text-amber-300">{chart.dateInfo.solarTermName}</span>
            </div>
          </div>

          <div>
            <div className="text-[11px] text-slate-400">四柱干支（重点看月建与日辰）</div>
            <div className="mt-1 flex flex-wrap gap-1.5 text-xs font-bold">
              <span className="rounded bg-white/10 px-2 py-0.5 text-slate-200">{chart.dateInfo.year.ganZhi}年</span>
              <span className="rounded border border-amber-400/60 bg-amber-500/20 px-2 py-0.5 text-amber-200">
                {chart.dateInfo.month.ganZhi}月(月建)
              </span>
              <span className="rounded border border-sky-400/60 bg-sky-500/20 px-2 py-0.5 text-sky-200">
                {chart.dateInfo.day.ganZhi}日(日辰)
              </span>
              <span className="rounded bg-white/10 px-2 py-0.5 text-slate-200">{chart.dateInfo.hour.ganZhi}时</span>
            </div>
            <div className="mt-1 text-xs text-purple-300">
              {chart.dateInfo.xunName} · 日旬空：<span className="font-bold">{chart.dateInfo.xunKong.join('、')}</span>
            </div>
          </div>

          <div>
            <div className="text-[11px] text-slate-400">本卦信息</div>
            <div className="mt-1 flex items-center gap-2">
              <span className="font-serif-cn text-base font-bold text-amber-100">{chart.mainHex.name}</span>
              <span className="rounded border border-amber-400/30 bg-amber-500/10 px-1.5 py-0.5 text-[11px] text-amber-200">
                {chart.mainHex.palaceName}({chart.mainHex.palaceElement})
              </span>
              <span className="text-xs text-slate-400">{chart.mainHex.generation}卦</span>
            </div>
            <div className="mt-1 flex flex-wrap gap-1">
              {chart.mainHex.attributes?.map((a) => (
                <span key={a} className="rounded bg-rose-500/15 px-1.5 py-0.5 text-[10px] text-rose-200">
                  {a}
                </span>
              ))}
            </div>
          </div>

          <div>
            <div className="text-[11px] text-slate-400">变卦信息</div>
            {chart.changedHex ? (
              <>
                <div className="mt-1 flex items-center gap-2">
                  <span className="font-serif-cn text-base font-bold text-rose-100">{chart.changedHex.name}</span>
                  <span className="rounded border border-rose-400/30 bg-rose-500/10 px-1.5 py-0.5 text-[11px] text-rose-200">
                    {chart.changedHex.palaceName}({chart.changedHex.palaceElement})
                  </span>
                </div>
                <div className="mt-1 text-xs text-slate-400">
                  动爻：第 {chart.movingPositions.join('、')} 爻
                  {chart.changedHex.attributes?.length ? ` · ${chart.changedHex.attributes.join(' / ')}` : ''}
                </div>
              </>
            ) : (
              <div className="mt-1 text-sm text-slate-400">六爻安静，无变卦</div>
            )}
          </div>
        </div>

        {/* Mobile View Switcher */}
        <div className="flex items-center justify-between border-b border-white/10 bg-white/[0.02] px-4 py-2 text-[11px] md:hidden">
          <span className="text-slate-400">六爻明细（自上而下）</span>
          <button
            type="button"
            onClick={() => setMobileTableMode((v) => !v)}
            className="cursor-pointer rounded-lg border border-amber-400/35 bg-amber-500/10 px-2.5 py-1 text-amber-200"
          >
            {mobileTableMode ? '切回手机卡片视图' : '切换完整横表'}
          </button>
        </div>

        {/* Mobile Zero-Scroll Card List */}
        {!mobileTableMode && (
          <div className="divide-y divide-white/[0.08] p-3 md:hidden">
            {displayLines.map((line) => (
              <div
                key={line.pos}
                className={`rounded-2xl p-3 ${
                  line.isShi
                    ? 'bg-amber-500/[0.08]'
                    : line.isYing
                      ? 'bg-cyan-500/[0.06]'
                      : ''
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-bold text-slate-200">{line.posName}</span>
                    <span className={`text-xs font-semibold ${SIX_GOD_COLOR[line.sixGod] || ''}`}>
                      {line.sixGod}
                    </span>
                    <span className="font-bold text-amber-50">{line.liuQin}</span>
                    <span className={`rounded border px-1.5 py-0.5 font-mono text-[11px] font-semibold ${ELEM_BADGE[line.element] || ''}`}>
                      {line.stem}{line.branch}{line.element}
                    </span>
                  </div>
                  <div className="flex items-center gap-1.5">
                    {line.isShi && (
                      <span className="rounded bg-amber-400 px-1.5 py-0.5 text-[11px] font-extrabold text-[#160e02]">
                        世
                      </span>
                    )}
                    {line.isYing && (
                      <span className="rounded bg-cyan-400 px-1.5 py-0.5 text-[11px] font-extrabold text-[#041b24]">
                        应
                      </span>
                    )}
                    <span className="text-xs font-bold text-amber-300">
                      {line.code === 9 ? '○ 动' : line.code === 6 ? '× 动' : line.codeLabel}
                    </span>
                  </div>
                </div>

                {/* Bar + Changed line */}
                <div className="mt-2.5 flex items-center gap-3">
                  <div className="flex flex-1 items-center">
                    {line.isYang ? (
                      <div className={`h-2.5 w-full rounded-sm ${line.isMoving ? 'bg-gradient-to-r from-amber-300 to-rose-400' : 'bg-amber-200/80'}`} />
                    ) : (
                      <div className="flex w-full gap-3">
                        <div className={`h-2.5 flex-1 rounded-sm ${line.isMoving ? 'bg-rose-400' : 'bg-sky-200/75'}`} />
                        <div className={`h-2.5 flex-1 rounded-sm ${line.isMoving ? 'bg-amber-300' : 'bg-sky-200/75'}`} />
                      </div>
                    )}
                  </div>
                  {line.isMoving && line.changed && (
                    <div className="shrink-0 text-[11px]">
                      <span className="text-amber-300">→ </span>
                      <span className="font-semibold text-rose-100">{line.changed.liuQin}</span>
                      <span className="ml-1 font-mono text-rose-200">
                        {line.changed.branch}{line.changed.element}
                      </span>
                    </div>
                  )}
                </div>

                {/* Badges & FuShen */}
                <div className="mt-2 flex flex-wrap items-center gap-1 text-[10px]">
                  <span className="rounded bg-white/10 px-1.5 py-0.5 text-amber-100">月令{line.strengthLevel}</span>
                  <span className="rounded bg-white/5 px-1.5 py-0.5 text-slate-300">{line.monthRel}</span>
                  <span className="rounded bg-white/5 px-1.5 py-0.5 text-slate-300">{line.dayRel}</span>
                  <span className="rounded bg-white/5 px-1.5 py-0.5 text-slate-400">长生:{line.twelveStage}</span>
                  {line.statusBadges?.map((b) => (
                    <span key={b} className="rounded-full border border-amber-400/35 bg-amber-500/15 px-2 py-0.5 text-amber-200">
                      {b}
                    </span>
                  ))}
                  {line.isMoving && line.changed?.changeRelation && (
                    <span className="rounded-full border border-rose-400/40 bg-rose-500/15 px-2 py-0.5 text-rose-200">
                      {line.changed.changeRelation}
                    </span>
                  )}
                </div>

                {line.fuShen && (
                  <div className="mt-2 rounded-lg border border-purple-400/30 bg-purple-500/10 px-2.5 py-1 text-[11px] text-purple-200">
                    伏神：{line.fuShen.liuQin} {line.fuShen.stem}{line.fuShen.branch}{line.fuShen.element}（{line.fuShen.flyRel}）
                  </div>
                )}
              </div>
            ))}
          </div>
        )}

        {/* Full Detailed Table (Desktop always; Mobile when toggled) */}
        <div className={`overflow-x-auto ${mobileTableMode ? 'block' : 'hidden md:block'}`}>
          <table className="w-full min-w-[920px] border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-white/10 bg-white/[0.03] text-[11px] tracking-wider text-slate-400">
                <th className="px-3 py-3">爻位</th>
                <th className="px-3 py-3">六神</th>
                <th className="px-3 py-3">伏神（飞伏）</th>
                <th className="px-3 py-3">本卦六亲 · 干支</th>
                <th className="px-3 py-3 w-36">本卦爻象</th>
                <th className="px-3 py-3">世/应</th>
                <th className="px-3 py-3">月/日作用与旺衰</th>
                <th className="px-3 py-3">特殊状态标签</th>
                <th className="px-3 py-3">动变与变卦爻</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/[0.06]">
              {displayLines.map((line) => (
                <tr
                  key={line.pos}
                  className={`transition hover:bg-white/[0.04] ${
                    line.isShi
                      ? 'bg-amber-500/[0.06]'
                      : line.isYing
                        ? 'bg-cyan-500/[0.05]'
                        : ''
                  }`}
                >
                  <td className="px-3 py-3.5 font-semibold text-slate-200">
                    <div>{line.posName}</div>
                    <div className="text-[10px] text-slate-500">{line.codeLabel}</div>
                  </td>

                  <td className={`px-3 py-3.5 font-semibold ${SIX_GOD_COLOR[line.sixGod] || 'text-slate-200'}`}>
                    {line.sixGod}
                  </td>

                  <td className="px-3 py-3.5">
                    {line.fuShen ? (
                      <div className="rounded-lg border border-purple-400/30 bg-purple-500/10 px-2 py-1">
                        <div className="font-semibold text-purple-200">
                          {line.fuShen.liuQin} {line.fuShen.stem}{line.fuShen.branch}{line.fuShen.element}
                        </div>
                        <div className="text-[10px] text-purple-300/80">{line.fuShen.flyRel}</div>
                      </div>
                    ) : (
                      <span className="text-slate-600">—</span>
                    )}
                  </td>

                  <td className="px-3 py-3.5">
                    <div className="flex items-center gap-1.5">
                      <span className="font-bold text-amber-50">{line.liuQin}</span>
                      <span className={`rounded border px-1.5 py-0.5 font-mono font-semibold ${ELEM_BADGE[line.element] || ''}`}>
                        {line.stem}{line.branch}{line.element}
                      </span>
                    </div>
                  </td>

                  <td className="px-3 py-3.5">
                    <div className="flex items-center gap-2">
                      <div className="flex flex-1 items-center">
                        {line.isYang ? (
                          <div
                            className={`h-2.5 w-full rounded-sm ${
                              line.isMoving
                                ? 'bg-gradient-to-r from-amber-300 to-rose-400 shadow-[0_0_8px_rgba(245,158,11,0.45)]'
                                : 'bg-amber-200/80'
                            }`}
                          />
                        ) : (
                          <div className="flex w-full gap-2.5">
                            <div className={`h-2.5 flex-1 rounded-sm ${line.isMoving ? 'bg-rose-400' : 'bg-sky-200/75'}`} />
                            <div className={`h-2.5 flex-1 rounded-sm ${line.isMoving ? 'bg-amber-300' : 'bg-sky-200/75'}`} />
                          </div>
                        )}
                      </div>
                      <span className="w-4 text-center font-bold text-amber-300">
                        {line.code === 9 ? '○' : line.code === 6 ? '×' : ''}
                      </span>
                    </div>
                  </td>

                  <td className="px-3 py-3.5">
                    {line.isShi ? (
                      <span className="inline-block rounded-md bg-amber-400 px-2 py-0.5 font-extrabold text-[#160e02]">
                        世
                      </span>
                    ) : line.isYing ? (
                      <span className="inline-block rounded-md bg-cyan-400 px-2 py-0.5 font-extrabold text-[#041b24]">
                        应
                      </span>
                    ) : (
                      <span className="text-slate-600">—</span>
                    )}
                  </td>

                  <td className="px-3 py-3.5">
                    <div className="flex flex-wrap items-center gap-1">
                      <span className="rounded bg-white/10 px-1.5 py-0.5 text-amber-100">
                        月令{line.strengthLevel}
                      </span>
                      <span className="rounded bg-white/5 px-1.5 py-0.5 text-slate-300">
                        {line.monthRel}
                      </span>
                      <span className="rounded bg-white/5 px-1.5 py-0.5 text-slate-300">
                        {line.dayRel}
                      </span>
                    </div>
                    <div className="mt-1 text-[10px] text-slate-400">
                      日辰十二长生：<span className="text-slate-200">{line.twelveStage}</span>
                    </div>
                  </td>

                  <td className="px-3 py-3.5">
                    {line.statusBadges?.length ? (
                      <div className="flex flex-wrap gap-1">
                        {line.statusBadges.map((b) => {
                          const bad = b.includes('破') || b.includes('空') || b.includes('墓') || b.includes('克') || b.includes('退') || b.includes('绝')
                          const good = b.includes('临') || b.includes('生') || b.includes('进') || b.includes('暗动')
                          return (
                            <span
                              key={b}
                              className={`rounded-full px-2 py-0.5 text-[10px] font-medium ${
                                bad
                                  ? 'border border-rose-400/40 bg-rose-500/15 text-rose-200'
                                  : good
                                    ? 'border border-emerald-400/40 bg-emerald-500/15 text-emerald-200'
                                    : 'border border-amber-400/35 bg-amber-500/15 text-amber-200'
                              }`}
                            >
                              {b}
                            </span>
                          )
                        })}
                      </div>
                    ) : (
                      <span className="text-slate-600">常态</span>
                    )}
                  </td>

                  <td className="px-3 py-3.5">
                    {line.changed ? (
                      <div className={line.isMoving ? 'opacity-100' : 'opacity-45'}>
                        <div className="flex items-center gap-1.5">
                          {line.isMoving && <span className="text-amber-300">→</span>}
                          <span className="font-semibold text-rose-100">{line.changed.liuQin}</span>
                          <span className={`rounded border px-1.5 py-0.5 font-mono ${ELEM_BADGE[line.changed.element] || ''}`}>
                            {line.changed.stem}{line.changed.branch}{line.changed.element}
                          </span>
                        </div>
                        {line.isMoving && line.changed.changeRelation && (
                          <div className="mt-1 text-[11px] font-medium text-amber-300">
                            {line.changed.changeRelation}
                          </div>
                        )}
                      </div>
                    ) : (
                      <span className="text-slate-600">—</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* SECTION 2: 六亲主事选择（在表格下面、详细基础生克信息上面） */}
      <div className="glass-panel rounded-3xl border-amber-400/40 p-5 sm:p-6">
        <div className="mb-4 flex flex-wrap items-start justify-between gap-4">
          <div>
            <div className="inline-flex items-center gap-1.5 rounded-full bg-amber-500/15 px-3 py-0.5 text-[11px] font-semibold text-amber-300">
              <Sparkles className="h-3 w-3" />
              下一步：选择六亲主事（定用神）
            </div>
            <h3 className="mt-2 font-serif-cn text-xl font-bold text-amber-50">
              你想看哪一类事情的结果？请选择对应六亲
            </h3>
            <p className="mt-1 text-xs text-slate-400">
              不确定怎么选没关系，点击右侧「问 AI」会自动复制包含本卦信息的提示词并跳转到 DeepSeek 帮你选定用神。
            </p>
          </div>

          <button
            type="button"
            onClick={handleAskAIForLiuQin}
            className="inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl border border-sky-400/50 bg-sky-500/15 px-4 py-2.5 text-xs font-semibold text-sky-100 shadow-[0_0_20px_rgba(56,189,248,0.18)] transition hover:border-sky-300 hover:bg-sky-500/25 sm:w-auto"
          >
            <Bot className="h-4 w-4 text-sky-300" />
            <span>不知道怎么选？问 AI (DeepSeek)</span>
            <Copy className="h-3.5 w-3.5 opacity-75" />
            <ExternalLink className="h-3.5 w-3.5 opacity-75" />
          </button>
        </div>

        {/* 5 LiuQin Cards */}
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
          {liuQinOptions.map((opt) => {
            const active = selectedLiuQin === opt.key
            const genderHint =
              chart.gender === '男' ? opt.maleHint : chart.gender === '女' ? opt.femaleHint : undefined

            return (
              <button
                key={opt.key}
                type="button"
                onClick={() => onSelectLiuQin(opt.key)}
                className={`flex cursor-pointer flex-col justify-between rounded-2xl border p-3.5 text-left transition ${
                  active
                    ? 'border-amber-400 bg-amber-500/20 shadow-[0_0_24px_rgba(245,158,11,0.25)]'
                    : 'border-white/10 bg-black/30 hover:border-amber-400/40 hover:bg-white/[0.05]'
                }`}
              >
                <div>
                  <div className="flex items-center justify-between">
                    <span className="font-serif-cn text-lg font-bold text-amber-100">{opt.title}</span>
                    {active && <CheckCircle2 className="h-4 w-4 text-amber-300" />}
                  </div>
                  <div className="mt-0.5 text-[11px] font-medium text-amber-300/80">{opt.subtitle}</div>
                  <div className="mt-2.5 flex flex-wrap gap-1">
                    {opt.references.map((ref) => (
                      <span
                        key={ref}
                        className="rounded bg-white/[0.07] px-1.5 py-0.5 text-[10px] text-slate-300"
                      >
                        {ref}
                      </span>
                    ))}
                  </div>
                </div>
                {genderHint && (
                  <div className="mt-2.5 rounded-lg bg-rose-500/15 px-2 py-1 text-[10px] text-rose-200">
                    {genderHint}
                  </div>
                )}
              </button>
            )
          })}
        </div>

        <div className="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-white/10 pt-4">
          <div className="text-xs text-slate-300">
            {selectedLiuQin ? (
              <>
                已选定主事六亲：<span className="font-bold text-amber-300">{selectedLiuQin}</span>，点击右侧按钮启动「五行实物化小人剧场」自动分析卦象。
              </>
            ) : (
              '请点击上方任意一个六亲主事卡片以开启自动断卦动效。'
            )}
          </div>
          <button
            type="button"
            disabled={!selectedLiuQin || analyzing}
            onClick={onStartAnalysis}
            className="gold-btn inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl px-7 py-3 text-sm font-bold tracking-wider text-[#150f05] transition disabled:cursor-not-allowed disabled:opacity-40 sm:w-auto"
          >
            <Flame className="h-4 w-4" />
            <span>{analyzing ? '正在推演剧场...' : '开始自动分析卦象'}</span>
          </button>
        </div>
      </div>

      {/* SECTION 3: 基础生克、三合、空亡、墓库、日月建详细信息（在六亲选择区下方） */}
      <div className="glass-panel rounded-3xl p-5 sm:p-6">
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 className="font-serif-cn text-xl font-bold text-amber-100">
              本卦基础生克与特殊地支关系（共 {relations.length} 项）
            </h3>
            <p className="mt-1 text-xs text-slate-400">
              自动提取本卦中所有明显的日月建、动变生克、三合局、六合六冲、三刑、空亡、墓库与伏神影响。
            </p>
          </div>
          <div className="flex flex-wrap gap-1.5">
            {categories.map((cat) => (
              <button
                key={cat}
                type="button"
                onClick={() => setActiveCategory(cat)}
                className={`cursor-pointer rounded-lg px-2.5 py-1 text-xs transition ${
                  activeCategory === cat
                    ? 'border border-amber-400/70 bg-amber-500/20 text-amber-100'
                    : 'border border-white/10 bg-white/5 text-slate-400 hover:text-slate-200'
                }`}
              >
                {cat}
              </button>
            ))}
          </div>
        </div>

        {filteredRelations.length === 0 ? (
          <div className="rounded-xl bg-black/30 p-6 text-center text-sm text-slate-400">
            本卦该分类下无明显发动或特殊关系（六爻相对平和）。
          </div>
        ) : (
          <div className="grid gap-3 md:grid-cols-2">
            {filteredRelations.map((rel, idx) => {
              const st = IMPACT_STYLE[rel.impact] || IMPACT_STYLE.neutral
              return (
                <div key={idx} className={`rounded-2xl border p-4 ${st.border}`}>
                  <div className="mb-1.5 flex items-start justify-between gap-2">
                    <div className="flex items-center gap-2">
                      {rel.impact === 'negative' ? (
                        <AlertTriangle className="h-4 w-4 shrink-0 text-rose-300" />
                      ) : rel.impact === 'positive' ? (
                        <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-300" />
                      ) : (
                        <Info className="h-4 w-4 shrink-0 text-amber-300" />
                      )}
                      <span className="text-sm font-bold text-amber-50">{rel.title}</span>
                    </div>
                    <span className={`shrink-0 rounded-full px-2 py-0.5 text-[10px] font-semibold ${st.badge}`}>
                      {rel.category} · {st.label}
                    </span>
                  </div>
                  <p className="text-xs font-medium text-amber-100/90">{rel.summary}</p>
                  <p className="mt-1.5 text-xs leading-relaxed text-slate-300/85">{rel.detail}</p>
                </div>
              )
            })}
          </div>
        )}
      </div>
    </motion.div>
  )
}
