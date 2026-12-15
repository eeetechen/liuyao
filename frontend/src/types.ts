export interface Quote {
  text: string
  source: string
  tag: string
}

export interface CoinOption {
  code: number // 9, 8, 7, 6
  yaoName: string
  pattern: string
  coins: string[]
  isYang: boolean
  isMoving: boolean
  shortDesc: string
}

export interface CoinMode {
  id: string
  name: string
  yangFace: string
  yinFace: string
  noticeTip: string
  ruleTip: string
  options: CoinOption[]
}

export interface LiuQinOption {
  key: string
  title: string
  subtitle: string
  references: string[]
  maleHint?: string
  femaleHint?: string
}

export interface ConfigResponse {
  dailyQuote: Quote
  serverTime: string
  timezone: string
  coinModes: CoinMode[]
  baseNotices: string[]
  liuQinOptions: LiuQinOption[]
}

export interface Pillar {
  stem: string
  branch: string
  ganZhi: string
  stemIdx: number
  branchIdx: number
  element: string
}

export interface DateInfo {
  timestamp: string
  timezone: string
  solarDate: string
  solarTime: string
  lunarText: string
  solarTermName: string
  year: Pillar
  month: Pillar
  day: Pillar
  hour: Pillar
  xunKong: string[]
  xunKongIdx: number[]
  xunName: string
}

export interface FuShenInfo {
  stem: string
  branch: string
  branchIdx: number
  element: string
  liuQin: string
  flyRel: string
  flyRelDesc: string
}

export interface ChangedYaoInfo {
  isYang: boolean
  stem: string
  branch: string
  branchIdx: number
  element: string
  liuQin: string
  changeRelation: string
  changeTags: string[]
}

export interface YaoLine {
  pos: number
  posName: string
  code: number
  codeLabel: string
  isYang: boolean
  isMoving: boolean
  sixGod: string
  stem: string
  branch: string
  branchIdx: number
  element: string
  liuQin: string
  isShi: boolean
  isYing: boolean
  fuShen?: FuShenInfo
  changed?: ChangedYaoInfo
  statusBadges: string[]
  monthRel: string
  dayRel: string
  twelveStage: string
  isVoid: boolean
  voidType: string
  isMonthBroken: boolean
  isDayBroken: boolean
  isHiddenMove: boolean
  inDayTomb: boolean
  strengthLevel: string
}

export interface HexagramSummary {
  key: string
  name: string
  palaceName: string
  palaceElement: string
  generation: string
  upperName: string
  upperNature: string
  upperSymbol: string
  lowerName: string
  lowerNature: string
  lowerSymbol: string
  shiPos: number
  yingPos: number
  attributes: string[]
}

export interface EvolutionFrame {
  stepName: string
  hexName: string
  lines: boolean[]
  flippedPos: number // 0 = pure palace hex, 1..6 = single line flip, 123 = inner trigram restore
  shiPos: number
  yingPos: number
  reason: string
}

export interface DivinationChart {
  dateInfo: DateInfo
  gender: string
  question: string
  hasMoving: boolean
  movingPositions: number[]
  mainHex: HexagramSummary
  changedHex?: HexagramSummary
  lines: YaoLine[]
  shiExplain: string
  yingExplain: string
  palaceEvolution: EvolutionFrame[]
}

export interface RelationItem {
  category: string
  title: string
  impact: 'positive' | 'negative' | 'neutral' | 'mixed'
  involvedLines: number[]
  summary: string
  detail: string
}

export interface DivineResponse {
  chart: DivinationChart
  relations: RelationItem[]
  askLiuQinPrompt: string
}

export interface ActorVisualState {
  linePos: number
  label: string
  subLabel: string
  liuQin: string
  branch: string
  element: string
  isFuShen: boolean
  isYingOverlap: boolean
  power: number
  opacity: number
  tombState: 'none' | 'trapped' | 'peeking' | 'broken'
  boundState: 'none' | 'chained' | 'freed'
  hiddenState: 'none' | 'buried' | 'peeking' | 'emerged'
  cracked: boolean
  charred: boolean
  soaked: boolean
  buffLevel: number
  damageLevel: number
  statusTag: string
  sceneKey: string
}

export interface TimelineEvent {
  id: string
  act: 'shi' | 'target' | 'finale'
  phase: 'assemble' | 'month_day' | 'moving_line' | 'changed_line' | 'sanhe' | 'mediation' | 'park' | 'finale'
  sourceType: 'row' | 'month' | 'day' | 'line' | 'changed' | 'sanhe' | 'system'
  title: string
  roleBadge: string
  reasonTitle: string
  reasonDetail: string
  flyingChars?: string[]
  sourceLabel: string
  sourceLinePos: number
  targetActor: 'shi' | 'target' | 'both' | 'none'
  element: '金' | '木' | '水' | '火' | '土'
  polarity: 'positive' | 'negative' | 'neutral'
  intensity: 'weak' | 'medium' | 'strong'
  sceneKey: string
  sceneDesc: string
  specialTransition: string
  narration: string
  inactiveLines?: number[]
  shiAfter: ActorVisualState
  targetAfter: ActorVisualState
}

export interface YingQiItem {
  branches: string[]
  timeHint: string
  upcomingDates?: string[]
  upcomingMonths?: string[]
  ruleName: string
  reason: string
  priority: number
}

export interface ReportSection {
  title: string
  content: string
  bullets?: string[]
}

export interface VerdictInfo {
  grade: string
  tone: 'auspicious' | 'neutral' | 'ominous'
  score: number
  headline: string
  shiYingRelation: string
}

export interface AnalysisResult {
  targetLiuQin: string
  targetDescription: string
  yongOnYing: boolean
  yongOnShi: boolean
  yingLineSummary: string
  initialShi: ActorVisualState
  initialTarget: ActorVisualState
  finalShi: ActorVisualState
  finalTarget: ActorVisualState
  activeLines: number[]
  inactiveLines: number[]
  timeline: TimelineEvent[]
  verdict: VerdictInfo
  yingQiShort: string
  yingQiDatesShort?: string
  yingQiMonthsShort?: string
  yingQiReasonShort: string
  yingQiList: YingQiItem[]
  reportSections: ReportSection[]
  deepSeekPrompt: string
}
