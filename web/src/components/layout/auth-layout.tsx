import type { ReactNode } from "react"
import { Link } from "react-router-dom"
import { ArrowUpRight, Check, ShieldCheck, Sparkles } from "lucide-react"

import { BrandMark } from "@/components/layout/brand-mark"

export function AuthLayout({
  title,
  description,
  children,
  footer,
}: {
  title: string
  description?: ReactNode
  children: ReactNode
  footer?: ReactNode
}) {
  return (
    <div className="grid min-h-dvh bg-background lg:grid-cols-[1.05fr_1fr]">
      <section className="relative hidden overflow-hidden bg-[#0b1220] p-10 text-white lg:flex lg:flex-col lg:justify-between">
        <div
          className="pointer-events-none absolute inset-0 opacity-[0.35]"
          style={{
            backgroundImage:
              "radial-gradient(circle at 15% 15%, rgba(37,99,235,.55), transparent 36%), radial-gradient(circle at 80% 75%, rgba(14,165,233,.25), transparent 34%), linear-gradient(rgba(148,163,184,.08) 1px, transparent 1px), linear-gradient(90deg, rgba(148,163,184,.08) 1px, transparent 1px)",
            backgroundSize: "auto, auto, 44px 44px, 44px 44px",
          }}
        />
        <div className="relative">
          <div className="flex items-center gap-3 text-white">
            <div className="flex size-9 items-center justify-center rounded-xl bg-white/10 ring-1 ring-white/15">
              <svg viewBox="0 0 24 24" className="size-5" fill="none" aria-hidden="true">
                <path
                  d="M4 8.2 12 4l8 4.2v7.6L12 20l-8-4.2V8.2Z"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinejoin="round"
                />
                <path d="M4.8 8.6 12 12.6l7.2-4" stroke="currentColor" strokeWidth="1.4" />
                <path d="M12 12.6V19" stroke="currentColor" strokeWidth="1.4" />
              </svg>
            </div>
            <div>
              <div className="text-[15px] font-semibold tracking-tight">FMS</div>
              <div className="text-[10px] tracking-[0.16em] text-white/45 uppercase">
                Family Management Space
              </div>
            </div>
          </div>

          <div className="mt-24 max-w-xl">
            <div className="mb-5 inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/5 px-3 py-1 text-[11px] text-white/70">
              <Sparkles className="size-3.5" />
              多租户 · 资产 · 订阅 · 日程 · 账单
            </div>
            <h1 className="text-[38px] font-semibold leading-[1.15] tracking-tight">
              把家里的每一件东西，
              <br />
              放在该在的位置。
            </h1>
            <p className="mt-5 max-w-md text-sm leading-7 text-white/55">
              一个为家庭与个人空间设计的轻量管理系统：资产台账、会员订阅、周期账单、补货清单、日程任务和成员权限，全部收在一个工作台里。
            </p>

            <div className="mt-10 grid max-w-md gap-3">
              {[
                "多空间隔离，账号一次登录即可切换家庭",
                "细粒度角色权限与本人数据范围",
                "金额、汇率、到期日与账单统一留痕",
              ].map((item) => (
                <div key={item} className="flex items-center gap-2.5 text-[13px] text-white/65">
                  <span className="flex size-5 items-center justify-center rounded-full bg-white/8 ring-1 ring-white/10">
                    <Check className="size-3" />
                  </span>
                  {item}
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="relative flex items-center justify-between text-[11px] text-white/35">
          <div className="flex items-center gap-2">
            <ShieldCheck className="size-4" />
            Redis 会话 · 租户级数据隔离
          </div>
          <Link to="/login" className="inline-flex items-center gap-1 transition hover:text-white/70">
            FMS v0.1.0 <ArrowUpRight className="size-3" />
          </Link>
        </div>
      </section>

      <section className="flex min-h-dvh flex-col bg-background">
        <div className="flex items-center justify-between px-6 py-5 lg:hidden">
          <BrandMark />
          <span className="text-[11px] text-muted-foreground">FMS v0.1.0</span>
        </div>
        <div className="flex flex-1 items-center justify-center px-6 pb-16 lg:px-12">
          <div className="w-full max-w-[380px]">
            <div className="mb-8 hidden lg:block">
              <BrandMark />
            </div>
            <h2 className="text-2xl font-semibold tracking-tight text-foreground">{title}</h2>
            {description && (
              <div className="mt-2 text-[13px] leading-relaxed text-muted-foreground">{description}</div>
            )}
            <div className="mt-7">{children}</div>
            {footer && <div className="mt-6 text-center text-[12px] text-muted-foreground">{footer}</div>}
          </div>
        </div>
      </section>
    </div>
  )
}
