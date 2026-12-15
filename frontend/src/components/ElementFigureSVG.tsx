import React from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import type { ActorVisualState } from '../types'

interface ElementFigureSVGProps {
  actor: ActorVisualState
  role: 'shi' | 'target'
  gender: string
  activeSceneKey?: string
  activePolarity?: 'positive' | 'negative' | 'neutral'
  isTargeted?: boolean
  isAssembling?: boolean
  assemblingChars?: string[]
  incomingChars?: string[]
  incomingSourceType?: 'row' | 'month' | 'day' | 'line' | 'changed' | 'sanhe' | 'system'
  compact?: boolean
}

const ELEM_PALETTE: Record<string, { main: string; light: string; glow: string }> = {
  木: { main: '#10b981', light: '#6ee7b7', glow: 'rgba(16,185,129,0.45)' },
  火: { main: '#f43f5e', light: '#fda4af', glow: 'rgba(244,63,94,0.48)' },
  土: { main: '#f59e0b', light: '#fde68a', glow: 'rgba(245,158,11,0.45)' },
  金: { main: '#cbd5e1', light: '#f8fafc', glow: 'rgba(226,232,240,0.45)' },
  水: { main: '#0ea5e9', light: '#7dd3fc', glow: 'rgba(14,165,233,0.48)' },
}

/**
 * Renders full-canvas atmospheric & tangible effects (Sun, Moon, 30 Five-Element physical scenes).
 * ViewBox is 280 x 260, character stands centered around x=140, y=135.
 */
function renderCinematicScene(sceneKey: string) {
  // ===== 日辰化太阳 (SUN) =====
  if (sceneKey.startsWith('sun_pos_')) {
    const strong = sceneKey.endsWith('strong')
    return (
      <g>
        {/* Diagonal golden sunbeam cone shining onto the character */}
        <motion.polygon
          points="224,44 76,225 196,225"
          fill="url(#sunBeamGrad)"
          initial={{ opacity: 0 }}
          animate={{ opacity: strong ? [0.45, 0.78, 0.55] : [0.3, 0.55, 0.35] }}
          transition={{ duration: 2.2, repeat: Infinity }}
        />
        {/* Radiant Sun orb in upper-right sky */}
        <motion.g
          initial={{ scale: 0.2, opacity: 0, x: -40, y: -30 }}
          animate={{ scale: strong ? 1.15 : 0.95, opacity: 1, x: 0, y: 0 }}
          transition={{ type: 'spring', stiffness: 160, damping: 14 }}
        >
          <motion.g
            animate={{ rotate: 360 }}
            transition={{ duration: 16, repeat: Infinity, ease: 'linear' }}
            style={{ transformOrigin: '226px 46px' }}
          >
            {[0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330].map((deg) => (
              <line
                key={deg}
                x1="226"
                y1="14"
                x2="226"
                y2="24"
                stroke="#fde047"
                strokeWidth="3"
                strokeLinecap="round"
                transform={`rotate(${deg} 226 46)`}
              />
            ))}
          </motion.g>
          <circle cx="226" cy="46" r="24" fill="url(#sunCoreGrad)" filter="url(#softGlow)" />
          <text x="226" y="50" textAnchor="middle" fill="#7c2d12" fontSize="13" fontWeight="900">
            日
          </text>
        </motion.g>
        {/* Floating golden motes */}
        {[105, 138, 165, 188].map((x, i) => (
          <motion.circle
            key={x}
            cx={x}
            cy={110 + i * 24}
            r="2.8"
            fill="#fef08a"
            animate={{ y: [0, -18, 0], opacity: [0.2, 1, 0.2] }}
            transition={{ duration: 1.8, delay: i * 0.3, repeat: Infinity }}
          />
        ))}
      </g>
    )
  }

  if (sceneKey.startsWith('sun_neg_')) {
    return (
      <g>
        {/* Blazing crimson eclipse sun scorching down */}
        <motion.polygon
          points="224,46 82,222 195,222"
          fill="url(#crimsonBeamGrad)"
          animate={{ opacity: [0.35, 0.65, 0.35] }}
          transition={{ duration: 1.3, repeat: Infinity }}
        />
        <motion.g initial={{ scale: 0.3, opacity: 0 }} animate={{ scale: 1, opacity: 1 }}>
          <circle cx="226" cy="46" r="26" fill="#dc2626" opacity="0.45" filter="url(#softGlow)" />
          <circle cx="226" cy="46" r="20" fill="#ef4444" stroke="#fca5a5" strokeWidth="2.5" />
          <circle cx="220" cy="42" r="14" fill="#1e1b2e" opacity="0.72" />
          <text x="226" y="50" textAnchor="middle" fill="#fecaca" fontSize="12" fontWeight="bold">
            日克
          </text>
        </motion.g>
      </g>
    )
  }

  // ===== 月建化明月 (MOON) =====
  if (sceneKey.startsWith('moon_pos_')) {
    return (
      <g>
        {/* Silver moonlight beam from upper-left */}
        <motion.polygon
          points="56,46 88,225 204,225"
          fill="url(#moonBeamGrad)"
          animate={{ opacity: [0.35, 0.68, 0.4] }}
          transition={{ duration: 2.4, repeat: Infinity }}
        />
        <motion.g
          initial={{ scale: 0.2, opacity: 0, x: 30 }}
          animate={{ scale: 1, opacity: 1, x: 0 }}
          transition={{ type: 'spring', stiffness: 150, damping: 14 }}
        >
          <circle cx="56" cy="48" r="26" fill="#bae6fd" opacity="0.22" filter="url(#softGlow)" />
          <path
            d="M66 28 A20 20 0 1 0 66 68 A15 15 0 1 1 66 28 Z"
            fill="#e0f2fe"
            stroke="#7dd3fc"
            strokeWidth="1.5"
          />
          <circle cx="72" cy="34" r="2.2" fill="#fde68a" />
          <circle cx="34" cy="32" r="1.8" fill="#fde68a" />
          <text x="52" y="84" textAnchor="middle" fill="#bae6fd" fontSize="10" fontWeight="bold">
            月建清辉
          </text>
        </motion.g>
      </g>
    )
  }

  if (sceneKey.startsWith('moon_neg_')) {
    return (
      <g>
        <motion.polygon
          points="56,46 88,225 204,225"
          fill="url(#frostBeamGrad)"
          animate={{ opacity: [0.25, 0.55, 0.25] }}
          transition={{ duration: 1.6, repeat: Infinity }}
        />
        <motion.g initial={{ scale: 0.3, opacity: 0 }} animate={{ scale: 1, opacity: 1 }}>
          <circle cx="56" cy="48" r="22" fill="#312e81" stroke="#818cf8" strokeWidth="2" />
          <polyline points="42,36 55,48 48,60 66,54" fill="none" stroke="#c7d2fe" strokeWidth="2.2" />
          <text x="56" y="84" textAnchor="middle" fill="#c7d2fe" fontSize="10" fontWeight="bold">
            寒月克破
          </text>
        </motion.g>
      </g>
    )
  }

  // ===== 五行实物化 30 场景 (高表现力大画幅版) =====
  switch (sceneKey) {
    // 水
    case 'water_pos_weak':
      return (
        <g>
          <motion.g animate={{ y: [0, -7, 0] }} transition={{ duration: 1.5, repeat: Infinity }}>
            <path d="M188 106 Q196 86 204 106 A8 8 0 1 1 188 106 Z" fill="#38bdf8" filter="url(#softGlow)" />
            <rect x="180" y="122" width="22" height="19" rx="4" fill="#0284c7" stroke="#e0f2fe" strokeWidth="2" />
            <path d="M202 126 Q211 131 202 136" fill="none" stroke="#e0f2fe" strokeWidth="2" />
          </motion.g>
          <motion.text x="206" y="96" fill="#7dd3fc" fontSize="12" fontWeight="bold" animate={{ opacity: [0.4, 1, 0.4] }} transition={{ duration: 1.2, repeat: Infinity }}>
            清露解渴!
          </motion.text>
        </g>
      )
    case 'water_pos_medium':
      return (
        <g>
          <motion.path
            d="M12 224 Q72 204 140 220 T268 214"
            fill="none"
            stroke="#0ea5e9"
            strokeWidth="16"
            strokeLinecap="round"
            opacity="0.55"
          />
          <motion.path
            d="M18 226 Q78 208 144 222 T262 216"
            fill="none"
            stroke="#bae6fd"
            strokeWidth="3.5"
            strokeDasharray="10 8"
            animate={{ strokeDashoffset: [0, -36] }}
            transition={{ duration: 1.2, repeat: Infinity, ease: 'linear' }}
          />
        </g>
      )
    case 'water_pos_strong':
      return (
        <g>
          <motion.ellipse
            cx="140"
            cy="222"
            rx="124"
            ry="28"
            fill="url(#lakeGrad)"
            animate={{ scale: [0.97, 1.03, 0.97] }}
            transition={{ duration: 2.4, repeat: Infinity }}
          />
          <motion.ellipse
            cx="140"
            cy="222"
            rx="92"
            ry="18"
            fill="none"
            stroke="#bae6fd"
            strokeWidth="2.5"
            strokeDasharray="10 6"
            animate={{ scale: [0.9, 1.1, 0.9], opacity: [0.85, 0.25, 0.85] }}
            transition={{ duration: 2, repeat: Infinity }}
          />
          {[56, 94, 186, 224].map((x, i) => (
            <motion.circle
              key={x}
              cx={x}
              cy={196 - (i % 2) * 24}
              r="4"
              fill="#e0f2fe"
              animate={{ y: [0, -32, 0], opacity: [0, 0.95, 0] }}
              transition={{ duration: 1.9, delay: i * 0.3, repeat: Infinity }}
            />
          ))}
        </g>
      )
    case 'water_neg_weak':
      return (
        <g>
          <g transform="translate(140, 32)">
            <ellipse cx="0" cy="6" rx="44" ry="15" fill="#475569" />
            <circle cx="-18" cy="0" r="15" fill="#64748b" />
            <circle cx="14" cy="-3" r="17" fill="#475569" />
          </g>
          {[-28, -10, 8, 26].map((dx, i) => (
            <motion.line
              key={dx}
              x1={140 + dx}
              y1={50}
              x2={134 + dx}
              y2={68}
              stroke="#7dd3fc"
              strokeWidth="2.4"
              strokeLinecap="round"
              animate={{ y: [0, 88], opacity: [0.95, 0] }}
              transition={{ duration: 0.85, delay: i * 0.16, repeat: Infinity }}
            />
          ))}
        </g>
      )
    case 'water_neg_medium':
      return (
        <g>
          <g transform="translate(140, 26)">
            <ellipse cx="0" cy="8" rx="68" ry="18" fill="#334155" />
            <circle cx="-30" cy="2" r="20" fill="#475569" />
            <circle cx="24" cy="0" r="22" fill="#334155" />
          </g>
          {[-50, -30, -10, 10, 30, 50].map((dx, i) => (
            <motion.line
              key={dx}
              x1={140 + dx}
              y1={46}
              x2={128 + dx}
              y2={74}
              stroke="#38bdf8"
              strokeWidth="2.8"
              animate={{ y: [0, 130], opacity: [0.95, 0] }}
              transition={{ duration: 0.6, delay: i * 0.09, repeat: Infinity }}
            />
          ))}
          <motion.path
            d="M16 206 Q75 190 140 206 T264 206 L264 248 L16 248 Z"
            fill="#0369a1"
            opacity="0.72"
            animate={{ y: [0, -4, 0] }}
            transition={{ duration: 1.1, repeat: Infinity }}
          />
        </g>
      )
    case 'water_neg_strong':
      return (
        <g>
          <motion.path
            d="M8 156 Q72 132 140 156 T272 152 L272 252 L8 252 Z"
            fill="#0c4a6e"
            opacity="0.82"
            animate={{ y: [0, -8, 0] }}
            transition={{ duration: 1.3, repeat: Infinity }}
          />
          <motion.path
            d="M8 166 Q76 144 140 166 T272 162"
            fill="none"
            stroke="#38bdf8"
            strokeWidth="4.5"
            animate={{ y: [0, -7, 0] }}
            transition={{ duration: 1.3, repeat: Infinity }}
          />
          {[102, 166, 182].map((cx, i) => (
            <motion.circle
              key={cx}
              cx={cx}
              cy={152}
              r={4 + i * 1.5}
              fill="none"
              stroke="#e0f2fe"
              strokeWidth="2"
              animate={{ y: [0, -52], opacity: [0.95, 0] }}
              transition={{ duration: 1.15, delay: i * 0.28, repeat: Infinity }}
            />
          ))}
        </g>
      )

    // 火
    case 'fire_pos_weak':
      return (
        <g transform="translate(202, 128)">
          <rect x="-4" y="8" width="8" height="46" rx="3" fill="#92400e" />
          <motion.path
            d="M0 -28 C14 -12 16 4 0 11 C-16 4 -14 -12 0 -28 Z"
            fill="#fb923c"
            filter="url(#softGlow)"
            animate={{ scale: [0.9, 1.14, 0.94] }}
            transition={{ duration: 0.65, repeat: Infinity }}
          />
          <path d="M0 -15 C7 -6 8 4 0 8 C-8 4 -7 -6 0 -15 Z" fill="#fef08a" />
        </g>
      )
    case 'fire_pos_medium':
      return (
        <g transform="translate(216, 206)">
          <line x1="-22" y1="18" x2="22" y2="10" stroke="#78350f" strokeWidth="6" strokeLinecap="round" />
          <line x1="-20" y1="10" x2="20" y2="19" stroke="#92400e" strokeWidth="6" strokeLinecap="round" />
          <motion.path
            d="M0 -38 C20 -14 22 8 0 14 C-22 8 -20 -14 0 -38 Z"
            fill="#f97316"
            filter="url(#softGlow)"
            animate={{ scaleY: [0.88, 1.15, 0.92] }}
            transition={{ duration: 0.55, repeat: Infinity }}
          />
          <path d="M0 -20 C10 -6 11 7 0 11 C-11 7 -10 -6 0 -20 Z" fill="#fef08a" />
        </g>
      )
    case 'fire_pos_strong':
      return (
        <g>
          <motion.circle
            cx="140"
            cy="142"
            r="96"
            fill="url(#warmHearthGrad)"
            animate={{ scale: [0.96, 1.06, 0.96] }}
            transition={{ duration: 1.9, repeat: Infinity }}
          />
          <path
            d="M44 228 L44 128 Q140 62 236 128 L236 228"
            fill="none"
            stroke="#fb923c"
            strokeWidth="4"
            strokeDasharray="8 5"
            opacity="0.72"
          />
          {[-66, 0, 66].map((dx, i) => (
            <motion.path
              key={dx}
              d={`M${140 + dx} 222 C${152 + dx} 198 ${152 + dx} 184 ${140 + dx} 168 C${128 + dx} 184 ${128 + dx} 198 ${140 + dx} 222 Z`}
              fill="#fb923c"
              opacity="0.78"
              animate={{ scaleY: [0.84, 1.18, 0.84] }}
              transition={{ duration: 0.65, delay: i * 0.2, repeat: Infinity }}
            />
          ))}
        </g>
      )
    case 'fire_neg_weak':
      return (
        <g>
          <motion.path
            d="M90 162 C100 146 102 136 90 124 C78 136 80 146 90 162 Z"
            fill="#f97316"
            animate={{ scale: [0.8, 1.24, 0.72] }}
            transition={{ duration: 0.45, repeat: Infinity }}
          />
          <motion.circle
            cx="84"
            cy="120"
            r="8"
            fill="#94a3b8"
            animate={{ y: [0, -28], opacity: [0.8, 0] }}
            transition={{ duration: 1, repeat: Infinity }}
          />
          <text x="52" y="122" fill="#fdba74" fontSize="11" fontWeight="bold">衣角起火·拍灭!</text>
        </g>
      )
    case 'fire_neg_medium':
      return (
        <g>
          {[74, 206].map((x, i) => (
            <motion.path
              key={x}
              d={`M${x} 206 C${x + 18} 174 ${x + 16} 156 ${x} 136 C${x - 16} 156 ${x - 18} 174 ${x} 206 Z`}
              fill="#ef4444"
              opacity="0.88"
              animate={{ scaleY: [0.88, 1.22, 0.88] }}
              transition={{ duration: 0.5, delay: i * 0.18, repeat: Infinity }}
            />
          ))}
          {[104, 140, 176].map((cx, i) => (
            <motion.circle
              key={cx}
              cx={cx}
              cy={88}
              r={12 + i * 2}
              fill="#64748b"
              animate={{ y: [0, -36], opacity: [0.65, 0] }}
              transition={{ duration: 1.25, delay: i * 0.2, repeat: Infinity }}
            />
          ))}
        </g>
      )
    case 'fire_neg_strong':
      return (
        <g>
          <motion.path
            d="M44 232 C38 152 80 86 140 46 C200 86 242 152 236 232 Z"
            fill="url(#scorchFireGrad)"
            opacity="0.62"
            animate={{ scale: [0.95, 1.07, 0.95] }}
            transition={{ duration: 0.42, repeat: Infinity }}
          />
          {[86, 140, 194].map((x, i) => (
            <motion.path
              key={x}
              d={`M${x} 230 C${x + 22} 184 ${x + 20} 150 ${x} 118 C${x - 20} 150 ${x - 22} 184 ${x} 230 Z`}
              fill="#f97316"
              opacity="0.78"
              animate={{ scaleY: [0.84, 1.24, 0.84] }}
              transition={{ duration: 0.46, delay: i * 0.14, repeat: Infinity }}
            />
          ))}
          <motion.path
            d="M140 52 Q152 34 136 14"
            fill="none"
            stroke="#cbd5e1"
            strokeWidth="4"
            strokeLinecap="round"
            animate={{ y: [0, -14], opacity: [0.9, 0.1] }}
            transition={{ duration: 1.1, repeat: Infinity }}
          />
        </g>
      )

    // 木
    case 'wood_pos_weak':
      return (
        <g>
          {[72, 208].map((x) => (
            <motion.g key={x} initial={{ scaleY: 0 }} animate={{ scaleY: 1 }} style={{ transformOrigin: `${x}px 226px` }}>
              <line x1={x} y1="226" x2={x} y2="192" stroke="#10b981" strokeWidth="4" />
              <ellipse cx={x - 10} cy="196" rx="10" ry="5" fill="#6ee7b7" transform={`rotate(-25 ${x - 10} 196)`} />
              <ellipse cx={x + 10} cy="192" rx="10" ry="5" fill="#34d399" transform={`rotate(25 ${x + 10} 192)`} />
            </motion.g>
          ))}
        </g>
      )
    case 'wood_pos_medium':
      return (
        <g>
          <g transform="translate(46, 0)">
            <line x1="0" y1="228" x2="8" y2="70" stroke="#10b981" strokeWidth="7" strokeLinecap="round" />
            <ellipse cx="22" cy="100" rx="22" ry="7" fill="#34d399" transform="rotate(-18 22 100)" />
            <ellipse cx="24" cy="144" rx="20" ry="6.5" fill="#6ee7b7" transform="rotate(-12 24 144)" />
          </g>
          <g transform="translate(234, 0)">
            <line x1="0" y1="228" x2="-8" y2="80" stroke="#10b981" strokeWidth="7" strokeLinecap="round" />
            <ellipse cx="-22" cy="112" rx="22" ry="7" fill="#34d399" transform="rotate(18 -22 112)" />
          </g>
        </g>
      )
    case 'wood_pos_strong':
      return (
        <g>
          <motion.circle
            cx="140"
            cy="78"
            r="84"
            fill="#065f46"
            opacity="0.45"
            animate={{ scale: [0.96, 1.05, 0.96] }}
            transition={{ duration: 2.5, repeat: Infinity }}
          />
          {[62, 102, 178, 218].map((cx, i) => (
            <motion.circle
              key={cx}
              cx={cx}
              cy={62 + (i % 2) * 24}
              r="6"
              fill={i % 2 === 0 ? '#f9a8d4' : '#6ee7b7'}
              animate={{ y: [0, 22, 0], opacity: [0.95, 0.3, 0.95] }}
              transition={{ duration: 2.1, delay: i * 0.28, repeat: Infinity }}
            />
          ))}
        </g>
      )
    case 'wood_neg_weak':
      return <motion.path d="M62 224 Q102 200 140 214 T218 222" fill="none" stroke="#65a30d" strokeWidth="5" animate={{ pathLength: [0.2, 1] }} transition={{ duration: 0.7 }} />
    case 'wood_neg_medium':
      return (
        <g>
          <path d="M68 176 Q140 132 212 174" fill="none" stroke="#65a30d" strokeWidth="5.5" />
          <path d="M68 136 Q140 182 212 138" fill="none" stroke="#4d7c0f" strokeWidth="5.5" />
          {[104, 140, 176].map((x) => (
            <polygon key={x} points={`${x},150 ${x + 6},138 ${x + 10},152`} fill="#a3e635" />
          ))}
        </g>
      )
    case 'wood_neg_strong':
      return (
        <g>
          <path d="M24 98 Q140 156 256 98" fill="none" stroke="#365314" strokeWidth="9" />
          <path d="M28 190 Q140 128 252 194" fill="none" stroke="#4d7c0f" strokeWidth="8" />
          <path d="M44 228 Q140 176 236 228" fill="none" stroke="#65a30d" strokeWidth="7" />
        </g>
      )

    // 金
    case 'metal_pos_weak':
      return (
        <g transform="translate(204, 152)">
          <circle cx="0" cy="0" r="21" fill="#334155" stroke="#fde047" strokeWidth="3.5" filter="url(#softGlow)" />
          <circle cx="0" cy="0" r="8" fill="#fbbf24" />
        </g>
      )
    case 'metal_pos_medium':
      return (
        <motion.g animate={{ y: [-6, 6, -6] }} transition={{ duration: 1.7, repeat: Infinity }}>
          <line x1="54" y1="88" x2="54" y2="156" stroke="#f8fafc" strokeWidth="5" strokeLinecap="round" />
          <line x1="44" y1="142" x2="64" y2="142" stroke="#fbbf24" strokeWidth="4" />
          <line x1="226" y1="88" x2="226" y2="156" stroke="#f8fafc" strokeWidth="5" strokeLinecap="round" />
          <line x1="216" y1="142" x2="236" y2="142" stroke="#fbbf24" strokeWidth="4" />
        </motion.g>
      )
    case 'metal_pos_strong':
      return (
        <g>
          <motion.circle
            cx="140"
            cy="144"
            r="96"
            fill="none"
            stroke="#fde68a"
            strokeWidth="3.5"
            strokeDasharray="16 8"
            animate={{ rotate: 360 }}
            transition={{ duration: 7, repeat: Infinity, ease: 'linear' }}
            style={{ transformOrigin: '140px 144px' }}
          />
          {[-78, 78].map((dx) => (
            <polygon
              key={dx}
              points={`${140 + dx},68 ${147 + dx},114 ${140 + dx},126 ${133 + dx},114`}
              fill="#f8fafc"
              stroke="#fbbf24"
              strokeWidth="1.8"
            />
          ))}
        </g>
      )
    case 'metal_neg_weak':
      return <motion.line x1="52" y1="112" x2="112" y2="154" stroke="#f8fafc" strokeWidth="3.5" animate={{ opacity: [0, 1, 0] }} transition={{ duration: 0.8, repeat: Infinity }} />
    case 'metal_neg_medium':
      return (
        <g>
          <motion.line x1="40" y1="84" x2="240" y2="178" stroke="#e2e8f0" strokeWidth="4.5" animate={{ opacity: [0.2, 1, 0.2] }} transition={{ duration: 0.75, repeat: Infinity }} />
          <motion.line x1="240" y1="84" x2="40" y2="178" stroke="#f8fafc" strokeWidth="4.5" animate={{ opacity: [1, 0.2, 1] }} transition={{ duration: 0.75, repeat: Infinity }} />
        </g>
      )
    case 'metal_neg_strong':
      return (
        <g>
          <motion.g animate={{ y: [-18, 6, -18] }} transition={{ duration: 0.85, repeat: Infinity }}>
            <polygon points="140,12 154,90 140,112 126,90" fill="#f8fafc" stroke="#f43f5e" strokeWidth="2.5" />
            <rect x="116" y="28" width="48" height="7" rx="3" fill="#f59e0b" />
          </motion.g>
          {[-34, 34].map((dx) => (
            <motion.circle key={dx} cx={140 + dx} cy={110} r="5" fill="#fde047" animate={{ scale: [0.5, 1.7, 0], opacity: [1, 0] }} transition={{ duration: 0.65, repeat: Infinity }} />
          ))}
        </g>
      )

    // 土
    case 'earth_pos_weak':
      return <rect x="64" y="212" width="152" height="18" rx="5" fill="#78716c" stroke="#e7e5e4" strokeWidth="2" />
    case 'earth_pos_medium':
      return <polygon points="36,232 58,196 222,196 244,232" fill="#92400e" opacity="0.78" stroke="#fbbf24" strokeWidth="2.5" />
    case 'earth_pos_strong':
      return (
        <g>
          <polygon points="12,236 74,136 140,184 206,134 268,236" fill="#78350f" opacity="0.55" stroke="#f59e0b" strokeWidth="2" />
          <rect x="52" y="208" width="176" height="22" rx="5" fill="#b45309" stroke="#fde68a" strokeWidth="2.5" />
        </g>
      )
    case 'earth_neg_weak':
      return <polyline points="48,224 98,214 140,228 182,212 232,224" fill="none" stroke="#d97706" strokeWidth="3.5" />
    case 'earth_neg_medium':
      return (
        <g>
          {[76, 196, 148].map((cx, i) => (
            <motion.polygon
              key={cx}
              points={`${cx},38 ${cx + 15},46 ${cx + 10},62 ${cx - 8},58`}
              fill="#a8a29e"
              stroke="#78716c"
              strokeWidth="2"
              animate={{ y: [0, 120], rotate: [0, 140] }}
              transition={{ duration: 1.05, delay: i * 0.22, repeat: Infinity }}
            />
          ))}
        </g>
      )
    case 'earth_neg_strong':
      return (
        <g>
          <motion.ellipse cx="140" cy="44" rx="56" ry="26" fill="#57534e" stroke="#a8a29e" strokeWidth="2.5" animate={{ y: [0, 12, 0] }} transition={{ duration: 1.3, repeat: Infinity }} />
          <ellipse cx="140" cy="222" rx="96" ry="16" fill="#78350f" opacity="0.75" />
        </g>
      )
    default:
      return null
  }
}

/**
 * Renders distinct stylized Chinese spirit avatars:
 * - Role 'shi': Refined Hanfu scholar/seeker avatar (gender-styled)
 * - Role 'target': Distinct LiuQin spirit emblem avatar (妻财元宝灵童 / 官鬼朱印星君 / 父母典籍书仙 / 子孙福禄灵童 / 兄弟玄佩侠影)
 */
function renderCharacterBody(
  actor: ActorVisualState,
  role: 'shi' | 'target',
  gender: string,
  pal: { main: string; light: string }
) {
  const isFemale = role === 'shi' && gender === '女'
  const isTarget = role === 'target'

  // Robe theme based on role / LiuQin
  let robePrimary = '#1e293b'
  let robeAccent = '#f59e0b'
  if (isTarget) {
    switch (actor.liuQin) {
      case '妻财':
        robePrimary = '#78350f'
        robeAccent = '#fde047'
        break
      case '官鬼':
        robePrimary = '#4c0519'
        robeAccent = '#fb7185'
        break
      case '父母':
        robePrimary = '#1e3a5f'
        robeAccent = '#93c5fd'
        break
      case '子孙':
        robePrimary = '#064e3b'
        robeAccent = '#6ee7b7'
        break
      default:
        robePrimary = '#1e1b4b'
        robeAccent = '#a5b4fc'
        break
    }
  }

  return (
    <g>
      {/* Flowing silk ribbon scarf behind shoulders */}
      <motion.path
        d="M84 144 Q58 164 68 192 M196 144 Q222 164 212 192"
        fill="none"
        stroke={robeAccent}
        strokeWidth="4.5"
        strokeLinecap="round"
        opacity="0.65"
        animate={{ y: [0, -3, 0] }}
        transition={{ duration: 3, repeat: Infinity }}
      />

      {/* Layered Hanfu Robe */}
      <path
        d="M106 204 L118 134 Q140 124 162 134 L174 204 Q140 214 106 204 Z"
        fill={robePrimary}
        stroke={pal.light}
        strokeWidth="2.4"
      />
      {/* Crossed collar */}
      <path d="M124 134 L144 156 L156 134" fill="none" stroke={robeAccent} strokeWidth="3" strokeLinejoin="round" />
      {/* Waist belt + jade ornament */}
      <path d="M115 166 Q140 174 165 166" fill="none" stroke={robeAccent} strokeWidth="4.5" />
      <circle cx="140" cy="171" r="4.5" fill="#fef08a" stroke={robePrimary} strokeWidth="1.2" />

      {/* Wide sleeves */}
      <path d="M118 138 Q94 154 96 174 Q108 176 116 164" fill={robePrimary} stroke={pal.light} strokeWidth="2" />
      <path d="M162 138 Q186 154 184 174 Q172 176 164 164" fill={robePrimary} stroke={pal.light} strokeWidth="2" />

      {/* Boots */}
      <ellipse cx="127" cy="212" rx="8" ry="5" fill="#0f172a" stroke={robeAccent} strokeWidth="1.5" />
      <ellipse cx="153" cy="212" rx="8" ry="5" fill="#0f172a" stroke={robeAccent} strokeWidth="1.5" />

      {/* Head with warm skin shading */}
      <circle
        cx="140"
        cy="100"
        r="28"
        fill={actor.charred ? '#334155' : 'url(#skinGrad)'}
        stroke={pal.light}
        strokeWidth="2.4"
      />

      {/* Hair / Crown / LiuQin Headpiece */}
      {actor.charred ? (
        <g>
          <path d="M110 88 Q116 58 130 72 Q140 50 150 72 Q164 58 170 88" fill="#0f172a" stroke="#1e293b" strokeWidth="3" />
          <ellipse cx="126" cy="110" rx="6" ry="3.2" fill="#0f172a" opacity="0.68" />
          <ellipse cx="154" cy="106" rx="5.5" ry="3" fill="#0f172a" opacity="0.62" />
        </g>
      ) : isTarget ? (
        <g>
          <path d="M112 96 Q116 68 140 68 Q164 68 168 96 Q152 82 140 84 Q128 82 112 96 Z" fill="#1e1b2e" />
          {/* Distinct LiuQin Crown / Emblem */}
          {actor.liuQin === '妻财' && (
            <g transform="translate(140, 62)">
              <path d="M-18 6 Q0 16 18 6 L13 -4 Q0 2 -13 -4 Z" fill="#f59e0b" stroke="#fef08a" strokeWidth="1.6" />
              <ellipse cx="0" cy="-4" rx="8" ry="4.5" fill="#fde047" />
            </g>
          )}
          {actor.liuQin === '官鬼' && (
            <g transform="translate(140, 62)">
              <rect x="-13" y="-6" width="26" height="14" rx="3" fill="#be123c" stroke="#fda4af" strokeWidth="1.6" />
              <line x1="-26" y1="2" x2="26" y2="2" stroke="#fda4af" strokeWidth="2.5" strokeLinecap="round" />
            </g>
          )}
          {actor.liuQin === '父母' && (
            <g transform="translate(140, 62)">
              <path d="M-14 6 L-10 -8 L10 -8 L14 6 Z" fill="#1d4ed8" stroke="#bfdbfe" strokeWidth="1.6" />
              <circle cx="0" cy="-1" r="3" fill="#fde047" />
            </g>
          )}
          {actor.liuQin === '子孙' && (
            <g transform="translate(140, 60)">
              <circle cx="-12" cy="4" r="6" fill="#059669" stroke="#a7f3d0" strokeWidth="1.4" />
              <circle cx="12" cy="4" r="6" fill="#059669" stroke="#a7f3d0" strokeWidth="1.4" />
              <polygon points="0,-10 3,-2 11,-2 5,3 7,11 0,6 -7,11 -5,3 -11,-2 -3,-2" fill="#fde047" />
            </g>
          )}
          {actor.liuQin === '兄弟' && (
            <g transform="translate(140, 62)">
              <path d="M-14 4 L0 -10 L14 4 Z" fill="#312e81" stroke="#a5b4fc" strokeWidth="1.6" />
              <circle cx="0" cy="-1" r="3.5" fill="#38bdf8" />
            </g>
          )}
        </g>
      ) : isFemale ? (
        <g>
          <path d="M112 96 Q116 68 140 68 Q164 68 168 96 Q152 82 140 84 Q128 82 112 96 Z" fill="#1e293b" />
          <circle cx="114" cy="74" r="8" fill="#1e293b" stroke="#fb7185" strokeWidth="1.8" />
          <circle cx="166" cy="74" r="8" fill="#1e293b" stroke="#fb7185" strokeWidth="1.8" />
          <line x1="168" y1="68" x2="180" y2="58" stroke="#fde047" strokeWidth="2.2" strokeLinecap="round" />
        </g>
      ) : (
        <g>
          <path d="M112 96 Q116 68 140 68 Q164 68 168 96 Q152 82 140 84 Q128 82 112 96 Z" fill="#1e293b" />
          <circle cx="140" cy="64" r="8.5" fill="#1e293b" stroke="#fbbf24" strokeWidth="1.8" />
          <line x1="126" y1="64" x2="154" y2="64" stroke="#fde047" strokeWidth="2.2" strokeLinecap="round" />
        </g>
      )}

      {/* Expressive Face */}
      {actor.damageLevel >= 2 || actor.charred || actor.soaked ? (
        <g>
          <path d="M126 98 L134 104 M134 98 L126 104" stroke="#0f172a" strokeWidth="2.4" strokeLinecap="round" />
          <path d="M146 98 L154 104 M154 98 L146 104" stroke="#0f172a" strokeWidth="2.4" strokeLinecap="round" />
          <path d="M132 115 Q140 109 148 115" fill="none" stroke="#0f172a" strokeWidth="2.2" strokeLinecap="round" />
        </g>
      ) : actor.buffLevel >= 1 || actor.power >= 65 ? (
        <g>
          <path d="M125 101 Q130 94 135 101" fill="none" stroke="#0f172a" strokeWidth="2.6" strokeLinecap="round" />
          <path d="M145 101 Q150 94 155 101" fill="none" stroke="#0f172a" strokeWidth="2.6" strokeLinecap="round" />
          <ellipse cx="121" cy="108" rx="4.5" ry="2.5" fill="#fb7185" opacity="0.45" />
          <ellipse cx="159" cy="108" rx="4.5" ry="2.5" fill="#fb7185" opacity="0.45" />
          <path d="M131 112 Q140 120 149 112" fill="none" stroke="#be123c" strokeWidth="2.4" strokeLinecap="round" />
        </g>
      ) : (
        <g>
          <circle cx="129" cy="100" r="3.2" fill="#0f172a" />
          <circle cx="130" cy="99" r="1" fill="#ffffff" />
          <circle cx="151" cy="100" r="3.2" fill="#0f172a" />
          <circle cx="152" cy="99" r="1" fill="#ffffff" />
          <path d="M134 113 Q140 116 146 113" fill="none" stroke="#7c2d12" strokeWidth="2" strokeLinecap="round" />
        </g>
      )}

      {/* Handheld Prop for Target LiuQin */}
      {isTarget && actor.liuQin === '妻财' && (
        <g transform="translate(140, 158)">
          <path d="M-16 4 Q0 14 16 4 L12 -4 Q0 2 -12 -4 Z" fill="#fbbf24" stroke="#fef08a" strokeWidth="1.5" />
          <ellipse cx="0" cy="-4" rx="7" ry="3.5" fill="#fef08a" />
        </g>
      )}
      {isTarget && actor.liuQin === '父母' && (
        <g transform="translate(178, 152) rotate(-14)">
          <rect x="-11" y="-14" width="22" height="28" rx="3" fill="#fef3c7" stroke="#d97706" strokeWidth="1.6" />
          <line x1="-6" y1="-6" x2="6" y2="-6" stroke="#92400e" strokeWidth="1.5" />
          <line x1="-6" y1="0" x2="6" y2="0" stroke="#92400e" strokeWidth="1.5" />
          <line x1="-6" y1="6" x2="4" y2="6" stroke="#92400e" strokeWidth="1.5" />
        </g>
      )}
      {isTarget && actor.liuQin === '子孙' && (
        <g transform="translate(182, 156)">
          <circle cx="0" cy="-7" r="6" fill="#10b981" stroke="#a7f3d0" strokeWidth="1.5" />
          <circle cx="0" cy="6" r="10" fill="#059669" stroke="#a7f3d0" strokeWidth="1.5" />
        </g>
      )}
      {isTarget && actor.liuQin === '官鬼' && (
        <g transform="translate(180, 154)">
          <rect x="-10" y="-6" width="20" height="16" rx="2" fill="#e11d48" stroke="#fda4af" strokeWidth="1.5" />
          <text x="0" y="6" textAnchor="middle" fill="#ffe4e6" fontSize="9" fontWeight="bold">印</text>
        </g>
      )}
    </g>
  )
}

export const ElementFigureSVG: React.FC<ElementFigureSVGProps> = ({
  actor,
  role,
  gender,
  activeSceneKey,
  activePolarity,
  isTargeted,
  isAssembling = false,
  assemblingChars = [],
  incomingChars = [],
  incomingSourceType,
  compact = false,
}) => {
  const pal = ELEM_PALETTE[actor.element] || ELEM_PALETTE['土']
  const safeAssemblingChars = Array.isArray(assemblingChars) ? assemblingChars : []
  const safeIncomingChars = Array.isArray(incomingChars) ? incomingChars : []
  const isPeekingTomb = actor.tombState === 'peeking'
  const isTrappedTomb = actor.tombState === 'trapped'
  const isBrokenTomb = actor.tombState === 'broken'

  const shakeAnim =
    isTargeted && activePolarity === 'negative'
      ? { x: [0, -8, 8, -5, 5, 0] }
      : isTargeted && activePolarity === 'positive'
        ? { y: [0, -10, 0] }
        : { y: [0, -4, 0] }

  const backLayerKeys = [
    'sun_pos_weak', 'sun_pos_medium', 'sun_pos_strong', 'sun_neg_weak', 'sun_neg_medium', 'sun_neg_strong',
    'moon_pos_weak', 'moon_pos_medium', 'moon_pos_strong', 'moon_neg_weak', 'moon_neg_medium', 'moon_neg_strong',
    'fire_pos_strong', 'wood_pos_strong', 'earth_pos_strong', 'earth_pos_medium', 'water_pos_strong', 'water_pos_medium',
  ]
  const isBackLayer = activeSceneKey ? backLayerKeys.includes(activeSceneKey) : false

  return (
    <div className="relative flex flex-col items-center">
      <div className={`relative ${compact ? 'h-36 w-36 sm:h-52 sm:w-56' : 'h-60 w-68 sm:h-72 sm:w-80'}`}>
        <svg viewBox="0 0 280 260" className="h-full w-full overflow-visible">
          <defs>
            <filter id="softGlow" x="-40%" y="-40%" width="180%" height="180%">
              <feGaussianBlur stdDeviation="5" result="blur" />
              <feMerge>
                <feMergeNode in="blur" />
                <feMergeNode in="SourceGraphic" />
              </feMerge>
            </filter>
            <linearGradient id="skinGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#fff0d9" />
              <stop offset="100%" stopColor="#f5cfa0" />
            </linearGradient>
            <radialGradient id="sunCoreGrad" cx="45%" cy="45%" r="55%">
              <stop offset="0%" stopColor="#fef9c3" />
              <stop offset="55%" stopColor="#facc15" />
              <stop offset="100%" stopColor="#ea580c" />
            </radialGradient>
            <linearGradient id="sunBeamGrad" x1="1" y1="0" x2="0.4" y2="1">
              <stop offset="0%" stopColor="#fde047" stopOpacity="0.65" />
              <stop offset="65%" stopColor="#f59e0b" stopOpacity="0.22" />
              <stop offset="100%" stopColor="#f59e0b" stopOpacity="0" />
            </linearGradient>
            <linearGradient id="crimsonBeamGrad" x1="1" y1="0" x2="0.4" y2="1">
              <stop offset="0%" stopColor="#ef4444" stopOpacity="0.6" />
              <stop offset="100%" stopColor="#991b1b" stopOpacity="0" />
            </linearGradient>
            <linearGradient id="moonBeamGrad" x1="0" y1="0" x2="0.6" y2="1">
              <stop offset="0%" stopColor="#bae6fd" stopOpacity="0.58" />
              <stop offset="100%" stopColor="#38bdf8" stopOpacity="0" />
            </linearGradient>
            <linearGradient id="frostBeamGrad" x1="0" y1="0" x2="0.6" y2="1">
              <stop offset="0%" stopColor="#818cf8" stopOpacity="0.52" />
              <stop offset="100%" stopColor="#312e81" stopOpacity="0" />
            </linearGradient>
            <radialGradient id="warmHearthGrad" cx="50%" cy="55%" r="55%">
              <stop offset="0%" stopColor="#fde047" stopOpacity="0.72" />
              <stop offset="60%" stopColor="#f97316" stopOpacity="0.35" />
              <stop offset="100%" stopColor="#ea580c" stopOpacity="0" />
            </radialGradient>
            <linearGradient id="scorchFireGrad" x1="0" y1="1" x2="0" y2="0">
              <stop offset="0%" stopColor="#dc2626" />
              <stop offset="60%" stopColor="#f97316" />
              <stop offset="100%" stopColor="#fde047" />
            </linearGradient>
            <radialGradient id="lakeGrad" cx="50%" cy="50%" r="50%">
              <stop offset="0%" stopColor="#38bdf8" stopOpacity="0.65" />
              <stop offset="70%" stopColor="#0284c7" stopOpacity="0.45" />
              <stop offset="100%" stopColor="#0369a1" stopOpacity="0.1" />
            </radialGradient>
          </defs>

          {/* Back-layer Celestial / Elemental Scene */}
          {activeSceneKey && isBackLayer && renderCinematicScene(activeSceneKey)}

          {/* Mystic Bagua Halo Pedestal */}
          <ellipse
            cx="140"
            cy="220"
            rx="78"
            ry="16"
            fill={pal.main}
            opacity="0.16"
            stroke={pal.light}
            strokeWidth="1.5"
            strokeDasharray={actor.cracked ? '6 5' : undefined}
          />

          {/* Glowing Power Aura Ring */}
          {actor.buffLevel > 0 && (
            <motion.circle
              cx="140"
              cy="142"
              r={58 + actor.buffLevel * 10}
              fill="none"
              stroke={pal.light}
              strokeWidth={1.6 + actor.buffLevel * 0.5}
              opacity={0.25 + actor.buffLevel * 0.14}
              animate={{ scale: [0.95, 1.05, 0.95] }}
              transition={{ duration: 2.2, repeat: Infinity }}
            />
          )}

          {/* Assembling Character Particle Convergence (文字拆开组成小人!) */}
          <AnimatePresence>
            {isAssembling && safeAssemblingChars.length > 0 && (
              <g>
                {safeAssemblingChars.map((ch, idx) => {
                  const angle = (idx / safeAssemblingChars.length) * Math.PI * 2
                  const startX = 140 + Math.cos(angle) * 115
                  const startY = 125 + Math.sin(angle) * 95
                  return (
                    <motion.g
                      key={ch + idx}
                      initial={{ x: startX - 140, y: startY - 125, opacity: 1, scale: 1.45 }}
                      animate={{ x: 0, y: 0, opacity: [1, 1, 0], scale: [1.45, 1.05, 0.35] }}
                      transition={{ duration: 1.05, delay: idx * 0.06, ease: 'easeInOut' }}
                    >
                      <circle cx="140" cy="125" r="15" fill="rgba(245,158,11,0.22)" stroke="#fde047" strokeWidth="1.5" />
                      <text x="140" y="130" textAnchor="middle" fill="#fef08a" fontSize="14" fontWeight="bold">
                        {ch}
                      </text>
                    </motion.g>
                  )
                })}
                <motion.circle
                  cx="140"
                  cy="132"
                  r="18"
                  fill="#fde047"
                  initial={{ scale: 0, opacity: 0 }}
                  animate={{ scale: [0, 3.8, 0], opacity: [0, 0.65, 0] }}
                  transition={{ duration: 0.9, delay: 0.55 }}
                />
              </g>
            )}
          </AnimatePresence>

          {/* Incoming Flying Characters that morph into Sun/Moon/Elemental Effect! */}
          <AnimatePresence>
            {safeIncomingChars.length > 0 && isTargeted && !isAssembling && (
              <g>
                {safeIncomingChars.slice(0, 6).map((ch, idx) => {
                  const endX = incomingSourceType === 'day' ? 226 : incomingSourceType === 'month' ? 56 : 140
                  const endY = incomingSourceType === 'day' || incomingSourceType === 'month' ? 46 : 128
                  const startX = 70 + idx * 28
                  return (
                    <motion.g
                      key={`${activeSceneKey}-${ch}-${idx}`}
                      initial={{ x: startX - endX, y: -60 - endY, opacity: 1, scale: 1.25 }}
                      animate={{ x: 0, y: 0, opacity: [1, 1, 0], scale: [1.25, 0.9, 0.2] }}
                      transition={{ duration: 0.72, delay: idx * 0.05, ease: 'easeInOut' }}
                    >
                      <rect x={endX - 12} y={endY - 12} width="24" height="24" rx="6" fill="rgba(15,23,42,0.9)" stroke="#fbbf24" strokeWidth="1.4" />
                      <text x={endX} y={endY + 5} textAnchor="middle" fill="#fde68a" fontSize="13" fontWeight="bold">
                        {ch}
                      </text>
                    </motion.g>
                  )
                })}
              </g>
            )}
          </AnimatePresence>

          {/* Main Character (smoothly fades in from char assembly & responds to Void/Damage) */}
          <motion.g
            initial={isAssembling ? { opacity: 0, scale: 0.45 } : false}
            animate={{
              opacity: actor.opacity,
              scale: 1,
              ...shakeAnim,
            }}
            transition={{
              opacity: { duration: isAssembling ? 0.8 : 0.65, delay: isAssembling ? 0.45 : 0 },
              scale: { duration: 0.65, delay: isAssembling ? 0.45 : 0 },
              x: { duration: 0.48 },
              y: { duration: isTargeted ? 0.6 : 2.6, repeat: isTargeted ? 1 : Infinity },
            }}
          >
            {renderCharacterBody(actor, role, gender, pal)}
          </motion.g>

          {/* Void status tag */}
          {actor.opacity < 0.85 && (
            <text x="140" y="42" textAnchor="middle" fill="#d8b4fe" fontSize="12" fontWeight="bold">
              {actor.opacity < 0.45 ? '旬空 · 虚化' : '受生 · 渐趋凝实'}
            </text>
          )}

          {/* TOMB STATES: trapped / peeking (破洞探头喘气) / broken (打破墓库) */}
          {isTrappedTomb && (
            <motion.g initial={{ opacity: 0, scale: 0.9 }} animate={{ opacity: 1, scale: 1 }}>
              <path
                d="M72 222 L72 96 Q140 44 208 96 L208 222 Z"
                fill="rgba(24, 18, 43, 0.74)"
                stroke="#a78bfa"
                strokeWidth="3"
              />
              {[106, 140, 174].map((x) => (
                <line key={x} x1={x} y1="74" x2={x} y2="222" stroke="#7c3aed" strokeWidth="2.6" opacity="0.65" />
              ))}
              <rect x="116" y="56" width="48" height="20" rx="4" fill="#4c1d95" stroke="#ddd6fe" strokeWidth="1.4" />
              <text x="140" y="70" textAnchor="middle" fill="#f5f3ff" fontSize="11" fontWeight="bold">
                入墓受困
              </text>
            </motion.g>
          )}

          {isPeekingTomb && (
            <motion.g initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
              <path
                d="M72 222 L72 126 L104 126 L114 112 L166 112 L176 126 L208 126 L208 222 Z"
                fill="rgba(24, 18, 43, 0.78)"
                stroke="#c084fc"
                strokeWidth="2.8"
              />
              <polyline points="96,132 114,120 132,134 156,120 182,134" fill="none" stroke="#fde047" strokeWidth="2.4" />
              <motion.text
                x="200"
                y="88"
                fill="#6ee7b7"
                fontSize="11"
                fontWeight="bold"
                animate={{ y: [88, 80, 88] }}
                transition={{ duration: 1.4, repeat: Infinity }}
              >
                呼~打洞露头透气!
              </motion.text>
            </motion.g>
          )}

          {isBrokenTomb && (
            <motion.g initial={{ opacity: 1 }} animate={{ opacity: 0.8 }}>
              <motion.polygon points="54,160 80,148 70,178" fill="#6d28d9" stroke="#ddd6fe" animate={{ x: [-4, -26], y: [0, -14], rotate: -30 }} transition={{ duration: 0.75 }} />
              <motion.polygon points="226,154 202,144 214,174" fill="#6d28d9" stroke="#ddd6fe" animate={{ x: [4, 26], y: [0, -16], rotate: 32 }} transition={{ duration: 0.75 }} />
              <text x="140" y="42" textAnchor="middle" fill="#fde047" fontSize="13" fontWeight="bold">
                破墓而出!
              </text>
            </motion.g>
          )}

          {/* Chains */}
          {actor.boundState === 'chained' && (
            <g>
              <path d="M88 150 Q140 168 192 150" fill="none" stroke="#fbbf24" strokeWidth="5" strokeDasharray="8 5" />
              <path d="M90 176 Q140 158 190 176" fill="none" stroke="#f59e0b" strokeWidth="5" strokeDasharray="8 5" />
            </g>
          )}

          {/* FuShen veil */}
          {actor.hiddenState === 'buried' && (
            <g>
              <path d="M58 222 Q78 128 140 122 Q202 128 222 222 Z" fill="rgba(15, 23, 42, 0.74)" stroke="#64748b" strokeWidth="2.2" strokeDasharray="5 4" />
              <text x="140" y="182" textAnchor="middle" fill="#cbd5e1" fontSize="12" fontWeight="bold">
                伏藏飞神之下
              </text>
            </g>
          )}

          {/* Front-layer Tangible Five-Element Scene */}
          {activeSceneKey && !isBackLayer && renderCinematicScene(activeSceneKey)}
        </svg>
      </div>

      {/* Polished Nameplate & Energy Gauge */}
      <div className="mt-1 w-full max-w-[238px] rounded-2xl border border-amber-400/20 bg-black/55 px-3.5 py-2.5 text-center shadow-lg">
        <div className="flex items-center justify-center gap-1.5">
          <span className="text-sm font-bold text-amber-100">{actor.label}</span>
          {actor.isYingOverlap && (
            <span className="rounded bg-cyan-400/20 px-1.5 py-0.5 text-[10px] font-semibold text-cyan-200">
              临应
            </span>
          )}
        </div>
        <div className="mt-0.5 text-[11px] text-slate-400">{actor.subLabel}</div>

        <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-white/10">
          <motion.div
            animate={{ width: `${actor.power}%` }}
            transition={{ duration: 0.6 }}
            className={`h-full rounded-full ${
              actor.power >= 65
                ? 'bg-gradient-to-r from-emerald-400 to-amber-300'
                : actor.power >= 42
                  ? 'bg-gradient-to-r from-amber-400 to-yellow-300'
                  : 'bg-gradient-to-r from-rose-500 to-orange-400'
            }`}
          />
        </div>
        <div className="mt-1.5 flex items-center justify-between gap-2 text-[11px]">
          <span className="shrink-0 text-slate-400">气势 {actor.power}</span>
          <span className="truncate text-right font-medium text-amber-200/90" title={actor.statusTag}>
            {actor.statusTag}
          </span>
        </div>
      </div>
    </div>
  )
}
