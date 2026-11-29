import { useState, type ReactNode } from "react"

import Claude from "@lobehub/icons/es/Claude/components/Color"
import ClaudeCode from "@lobehub/icons/es/ClaudeCode/components/Mono"
import Cohere from "@lobehub/icons/es/Cohere/components/Color"
import Cursor from "@lobehub/icons/es/Cursor/components/Mono"
import DeepSeek from "@lobehub/icons/es/DeepSeek/components/Color"
import Doubao from "@lobehub/icons/es/Doubao/components/Color"
import ElevenLabs from "@lobehub/icons/es/ElevenLabs/components/Mono"
import Gemini from "@lobehub/icons/es/Gemini/components/Color"
import GithubCopilot from "@lobehub/icons/es/GithubCopilot/components/Mono"
import Google from "@lobehub/icons/es/Google/components/Color"
import Grok from "@lobehub/icons/es/Grok/components/Mono"
import HuggingFace from "@lobehub/icons/es/HuggingFace/components/Color"
import Hunyuan from "@lobehub/icons/es/Hunyuan/components/Color"
import Kimi from "@lobehub/icons/es/Kimi/components/Color"
import Midjourney from "@lobehub/icons/es/Midjourney/components/Mono"
import Minimax from "@lobehub/icons/es/Minimax/components/Color"
import Mistral from "@lobehub/icons/es/Mistral/components/Color"
import Ollama from "@lobehub/icons/es/Ollama/components/Mono"
import OpenAI from "@lobehub/icons/es/OpenAI/components/Mono"
import OpenCode from "@lobehub/icons/es/OpenCode/components/Mono"
import OpenRouter from "@lobehub/icons/es/OpenRouter/components/Color"
import Perplexity from "@lobehub/icons/es/Perplexity/components/Color"
import Poe from "@lobehub/icons/es/Poe/components/Color"
import Qwen from "@lobehub/icons/es/Qwen/components/Color"
import Spark from "@lobehub/icons/es/Spark/components/Color"
import Suno from "@lobehub/icons/es/Suno/components/Mono"
import XAI from "@lobehub/icons/es/XAI/components/Mono"
import Yuanbao from "@lobehub/icons/es/Yuanbao/components/Color"
import Zhipu from "@lobehub/icons/es/Zhipu/components/Color"
import Bilibili from "@lobehub/icons/es/Bilibili/components/Color"
import Baidu from "@lobehub/icons/es/Baidu/components/Color"
import Apple from "@lobehub/icons/es/Apple/components/Mono"
import Microsoft from "@lobehub/icons/es/Microsoft/components/Color"
import Notion from "@lobehub/icons/es/Notion/components/Mono"
import Github from "@lobehub/icons/es/Github/components/Mono"
import type { IconType } from "@lobehub/icons/es/types"

import { cn } from "@/lib/utils"

type BrandIcon = {
  keys: string[]
  icon: IconType
}

const aiBrands: BrandIcon[] = [
  { keys: ["claude code"], icon: ClaudeCode },
  { keys: ["claude", "anthropic"], icon: Claude },
  { keys: ["gemini"], icon: Gemini },
  { keys: ["google"], icon: Google },
  { keys: ["openai", "chatgpt", "gpt"], icon: OpenAI },
  { keys: ["deepseek", "深度求索"], icon: DeepSeek },
  { keys: ["qwen", "通义", "千问"], icon: Qwen },
  { keys: ["kimi", "moonshot", "月之暗面"], icon: Kimi },
  { keys: ["zhipu", "智谱"], icon: Zhipu },
  { keys: ["chatglm", "glm"], icon: Zhipu },
  { keys: ["doubao", "豆包"], icon: Doubao },
  { keys: ["yuanbao", "元宝", "腾讯元宝"], icon: Yuanbao },
  { keys: ["grok"], icon: Grok },
  { keys: ["xai", "x.ai"], icon: XAI },
  { keys: ["perplexity"], icon: Perplexity },
  { keys: ["mistral"], icon: Mistral },
  { keys: ["cohere"], icon: Cohere },
  { keys: ["huggingface", "hugging face"], icon: HuggingFace },
  { keys: ["openrouter"], icon: OpenRouter },
  { keys: ["ollama"], icon: Ollama },
  { keys: ["cursor"], icon: Cursor },
  { keys: ["opencode"], icon: OpenCode },
  { keys: ["github copilot", "copilot"], icon: GithubCopilot },
  { keys: ["midjourney"], icon: Midjourney },
  { keys: ["suno"], icon: Suno },
  { keys: ["elevenlabs", "eleven labs"], icon: ElevenLabs },
  { keys: ["poe"], icon: Poe },
  { keys: ["minimax"], icon: Minimax },
  { keys: ["hunyuan", "混元"], icon: Hunyuan },
  { keys: ["spark", "讯飞星火", "星火"], icon: Spark },
]

// 国内常用的消费类订阅品牌：lobehub/icons 里有官方彩色图标的直接复用
const consumerBrands: BrandIcon[] = [
  { keys: ["bilibili", "哔哩哔哩", "b站"], icon: Bilibili },
  { keys: ["baidu", "百度"], icon: Baidu },
  { keys: ["apple", "icloud"], icon: Apple },
  { keys: ["microsoft", "office", "365"], icon: Microsoft },
  { keys: ["notion"], icon: Notion },
  { keys: ["github"], icon: Github },
]

const presets = [
  {
    keys: ["quark", "夸克"],
    label: "夸",
    background: "linear-gradient(135deg, #2563eb, #38bdf8)",
  },
  {
    keys: ["netflix", "spotify", "youtube", "爱奇艺", "腾讯视频"],
    label: "▶",
    background: "linear-gradient(135deg, #dc2626, #f97316)",
  },
]

function hostOf(website?: string | null) {
  const raw = website?.trim()
  if (!raw) return null
  try {
    const url = new URL(/^[a-z][a-z0-9+.-]*:\/\//i.test(raw) ? raw : `https://${raw}`)
    return url.hostname.replace(/^www\./, "") || null
  } catch {
    return null
  }
}

// 品牌表里没有的服务，用站点 favicon 兜底；加载失败再退回首字
function FaviconMark({
  domain,
  size,
  className,
  fallback,
}: {
  domain: string
  size: number
  className?: string
  fallback: ReactNode
}) {
  const [failed, setFailed] = useState(false)
  if (failed) return <>{fallback}</>

  return (
    <span
      className={cn(
        "inline-flex flex-none items-center justify-center overflow-hidden rounded-md border border-border bg-card",
        className,
      )}
      style={{ width: size, height: size }}
      aria-hidden="true"
    >
      <img
        src={`https://favicon.im/${domain}?larger=true`}
        alt=""
        loading="lazy"
        referrerPolicy="no-referrer"
        className="object-contain"
        style={{ width: Math.round(size * 0.7), height: Math.round(size * 0.7) }}
        onError={() => setFailed(true)}
      />
    </span>
  )
}

export function ProviderMark({
  vendor,
  name,
  website,
  size = 34,
  className,
}: {
  vendor?: string | null
  name?: string | null
  website?: string | null
  size?: number
  className?: string
}) {
  const text = `${vendor ?? ""} ${name ?? ""}`.toLowerCase()
  const brand = [...aiBrands, ...consumerBrands].find((item) =>
    item.keys.some((key) => text.includes(key)),
  )
  const preset = presets.find((item) => item.keys.some((key) => text.includes(key)))
  const boxStyle = { width: size, height: size }
  const domain = hostOf(website)

  if (brand) {
    const Icon = brand.icon
    return (
      <span
        className={cn(
          "inline-flex flex-none items-center justify-center rounded-md border border-border bg-card text-foreground",
          className,
        )}
        style={boxStyle}
        aria-hidden="true"
      >
        <Icon size={Math.max(16, Math.round(size * 0.64))} />
      </span>
    )
  }

  const label = (vendor || name || "?").trim().slice(0, 2).toUpperCase()
  const fallback = (
    <span
      className={cn(
        "inline-flex flex-none items-center justify-center rounded-md font-semibold tracking-[-0.02em] text-white shadow-[inset_0_0_0_1px_rgba(255,255,255,0.18)]",
        className,
      )}
      style={{
        ...boxStyle,
        fontSize: Math.max(11, Math.round(size * 0.34)),
        background: preset?.background ?? "linear-gradient(135deg, #64748b, #94a3b8)",
      }}
      aria-hidden="true"
    >
      {preset?.label ?? label}
    </span>
  )

  if (domain) {
    return <FaviconMark domain={domain} size={size} className={className} fallback={fallback} />
  }

  return fallback
}
